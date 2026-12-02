package signaling

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"
)

type response struct {
	V       int            `json:"v"`
	Type    string         `json:"type"`
	Request string         `json:"request_id"`
	Payload map[string]any `json:"payload"`
}

func testServer(t *testing.T, cfg Config) (*Server, *httptest.Server) {
	t.Helper()
	s := NewServerWithConfig(t.Context(), cfg)
	h := httptest.NewServer(s)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		if e := s.Shutdown(ctx); e != nil {
			t.Error(e)
		}
		h.Close()
	})
	return s, h
}
func read(t *testing.T, c *websocket.Conn) response {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	_, data, e := c.Read(ctx)
	if e != nil {
		t.Fatal(e)
	}
	var r response
	if e = json.Unmarshal(data, &r); e != nil {
		t.Fatal(e)
	}
	return r
}
func dial(t *testing.T, h *httptest.Server) *websocket.Conn {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	c, _, e := websocket.Dial(ctx, "ws"+strings.TrimPrefix(h.URL, "http"), &websocket.DialOptions{HTTPHeader: http.Header{"Origin": []string{"http://localhost:8080"}}})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { c.CloseNow() })
	if r := read(t, c); r.Type != "hello" {
		t.Fatal(r)
	}
	return c
}
func send(t *testing.T, c *websocket.Conn, typ string, p any) {
	t.Helper()
	data, _ := json.Marshal(map[string]any{"v": 1, "type": typ, "request_id": "test", "payload": p})
	if e := c.Write(t.Context(), websocket.MessageText, data); e != nil {
		t.Fatal(e)
	}
}
func TestPairAndAuthorizedRelay(t *testing.T) {
	s, h := testServer(t, DefaultConfig())
	host, guest, third := dial(t, h), dial(t, h), dial(t, h)
	send(t, host, "create_room", map[string]any{})
	created := read(t, host)
	code := created.Payload["code"].(string)
	if len(code) != 6 {
		t.Fatal(code)
	}
	send(t, guest, "join_room", map[string]string{"code": code})
	if read(t, guest).Type != "join_pending" {
		t.Fatal("no pending")
	}
	pending := read(t, host)
	send(t, third, "join_room", map[string]string{"code": code})
	if read(t, third).Payload["code"] != "room_unavailable" {
		t.Fatal("third joined")
	}
	send(t, guest, "offer", map[string]any{"attempt_id": "00000000-0000-4000-8000-000000000001", "description": map[string]string{"type": "offer", "sdp": "test"}})
	if read(t, guest).Payload["code"] != "not_authorized" {
		t.Fatal("unconfirmed peer signaled")
	}
	send(t, host, "confirm_join", map[string]any{"pending_id": pending.Payload["pending_id"]})
	a, b := read(t, host), read(t, guest)
	if a.Type != "paired" || b.Type != "paired" || a.Payload["phrase"] != b.Payload["phrase"] {
		t.Fatal(a, b)
	}
	send(t, third, "join_room", map[string]string{"invite_token": created.Payload["invite_token"].(string)})
	if read(t, third).Payload["code"] != "room_unavailable" {
		t.Fatal("invite reused")
	}
	id := "00000000-0000-4000-8000-000000000001"
	offer := map[string]any{"attempt_id": id, "description": map[string]string{"type": "offer", "sdp": "test"}}
	send(t, guest, "offer", offer)
	if read(t, guest).Payload["code"] != "invalid_state" {
		t.Fatal("wrong offerer")
	}
	send(t, host, "offer", offer)
	if read(t, guest).Type != "offer" {
		t.Fatal("offer lost")
	}
	send(t, guest, "answer", map[string]any{"attempt_id": id, "description": map[string]string{"type": "answer", "sdp": "answer"}})
	if read(t, host).Type != "answer" {
		t.Fatal("answer lost")
	}
	send(t, guest, "ice_candidate", map[string]any{"attempt_id": "00000000-0000-4000-8000-000000000002", "candidate": nil})
	if read(t, guest).Payload["code"] != "invalid_state" {
		t.Fatal("stale candidate")
	}
	send(t, guest, "ice_candidate", map[string]any{"attempt_id": id, "candidate": nil})
	if read(t, host).Type != "ice_candidate" {
		t.Fatal("candidate lost")
	}
	send(t, third, "ice_config_request", map[string]any{})
	if read(t, third).Payload["code"] != "not_authorized" {
		t.Fatal("unpaired TURN")
	}
	send(t, host, "ice_config_request", map[string]any{})
	if read(t, host).Type != "ice_config" {
		t.Fatal("no ICE config")
	}
	send(t, host, "leave_room", map[string]any{})
	if read(t, host).Type != "peer_left" || read(t, guest).Type != "peer_left" {
		t.Fatal("cleanup notification")
	}
	if st := s.Snapshot(); st.Rooms != 0 || st.Paired != 1 {
		t.Fatal(st)
	}
}
func TestOriginAndFrameRejection(t *testing.T) {
	_, h := testServer(t, DefaultConfig())
	for _, origin := range []string{"", "https://evil.example", "http://localhost:8080.evil.example"} {
		c, r, e := websocket.Dial(t.Context(), "ws"+strings.TrimPrefix(h.URL, "http"), &websocket.DialOptions{HTTPHeader: http.Header{"Origin": []string{origin}}})
		if c != nil {
			c.CloseNow()
		}
		if e == nil || r.StatusCode != 403 {
			t.Fatalf("origin accepted: %q", origin)
		}
	}
	for _, tc := range []struct {
		typ    websocket.MessageType
		data   []byte
		status websocket.StatusCode
	}{{websocket.MessageBinary, []byte{1}, websocket.StatusUnsupportedData}, {websocket.MessageText, []byte(strings.Repeat("x", SignalLimit+1)), websocket.StatusMessageTooBig}} {
		c := dial(t, h)
		c.Write(t.Context(), tc.typ, tc.data)
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		_, _, e := c.Read(ctx)
		cancel()
		if websocket.CloseStatus(e) != tc.status {
			t.Fatalf("got %v: %v", websocket.CloseStatus(e), e)
		}
	}
	c := dial(t, h)
	for _, raw := range []string{`{"v":1,"type":"create_room","request_id":"x","payload":{},"from":"forged"}`, `{"v":1,"type":"create_room","request_id":"x","payload":{"unknown":1}}`, `{"v":1,"type":"create_room","request_id":"x","payload":{}} {}`, `{"v":1,"type":"create_room","request_id":"x","payload":null}`} {
		c.Write(t.Context(), websocket.MessageText, []byte(raw))
		if read(t, c).Payload["code"] != "invalid_message" {
			t.Fatal("invalid JSON accepted")
		}
	}
}
func TestShutdownAndConnectionIsolation(t *testing.T) {
	s, h := testServer(t, DefaultConfig())
	a, b := dial(t, h), dial(t, h)
	a.CloseNow()
	send(t, b, "create_room", map[string]any{})
	if read(t, b).Type != "room_created" {
		t.Fatal("sibling stopped")
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	if e := s.Shutdown(ctx); e != nil {
		t.Fatal(e)
	}
	if e := s.Shutdown(ctx); e != nil {
		t.Fatal(e)
	}
	if st := s.Snapshot(); st.Connections != 0 || st.Rooms != 0 {
		t.Fatal(st)
	}
	req := httptest.NewRequest("GET", "/ws", nil)
	req.Header.Set("Origin", "http://localhost:8080")
	r := httptest.NewRecorder()
	s.ServeHTTP(r, req)
	if r.Code != 503 {
		t.Fatal(r.Code)
	}
}
func fixture(t *testing.T) (*Server, func(time.Duration)) {
	var clock atomic.Int64
	clock.Store(time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC).UnixNano())
	cfg := DefaultConfig()
	cfg.Now = func() time.Time { return time.Unix(0, clock.Load()) }
	s := NewServerWithConfig(t.Context(), cfg)
	t.Cleanup(func() { s.Shutdown(context.Background()) })
	return s, func(d time.Duration) { clock.Add(int64(d)) }
}
func fakeClient(s *Server, id string) *client {
	ctx, cancel := context.WithCancel(s.ctx)
	c := &client{id: id, ip: id, ctx: ctx, cancel: cancel, out: make(chan []byte, QueueSize)}
	s.mu.Lock()
	s.clients[id] = c
	s.ips[id] = &ipLimit{active: 1}
	s.mu.Unlock()
	return c
}
func call(s *Server, c *client, typ string, p any) []delivery {
	data, _ := json.Marshal(map[string]any{"v": 1, "type": typ, "request_id": "x", "payload": p})
	return s.handle(c, data)
}
func payload(d delivery) map[string]any { var r response; json.Unmarshal(d.data, &r); return r.Payload }
func TestAtomicJoinAndExpiry(t *testing.T) {
	s, advance := fixture(t)
	host := fakeClient(s, "host")
	created := call(s, host, "create_room", map[string]any{})
	code := payload(created[0])["code"]
	guests := make([]*client, 20)
	for i := range guests {
		guests[i] = fakeClient(s, randomID())
	}
	var wins atomic.Int32
	var wg sync.WaitGroup
	for _, c := range guests {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ds := call(s, c, "join_room", map[string]any{"code": code})
			if len(ds) == 2 {
				wins.Add(1)
			}
		}()
	}
	wg.Wait()
	if wins.Load() != 1 {
		t.Fatal(wins.Load())
	}
	advance(31 * time.Second)
	s.sweep()
	s.mu.Lock()
	r := s.rooms[host.room]
	if r.pending != "" {
		t.Fatal("pending retained")
	}
	s.mu.Unlock()
	advance(10 * time.Minute)
	s.sweep()
	if s.Snapshot().Rooms != 0 {
		t.Fatal("expired room retained")
	}
	if len(s.codes) != 0 || len(s.invites) != 0 {
		t.Fatal("expired capability retained")
	}
}
func TestQueueOverflowDoesNotBlockOthers(t *testing.T) {
	s, _ := fixture(t)
	slow, fast := fakeClient(s, "slow"), fakeClient(s, "fast")
	for range QueueSize {
		slow.out <- []byte("queued")
	}
	s.dispatch([]delivery{event(slow, "hello", "", nil), event(fast, "hello", "", nil)})
	if slow.ctx.Err() == nil {
		t.Fatal("slow client not cancelled")
	}
	if fast.ctx.Err() != nil || len(fast.out) != 1 {
		t.Fatal("healthy client blocked")
	}
}
func TestRatesCapsAndIPExpiry(t *testing.T) {
	s, advance := fixture(t)
	s.config.MaxRooms = 1
	a, b := fakeClient(s, "a"), fakeClient(s, "b")
	call(s, a, "create_room", map[string]any{})
	if payload(call(s, b, "create_room", map[string]any{})[0])["code"] != "capacity_reached" {
		t.Fatal("cap bypass")
	}
	call(s, a, "leave_room", map[string]any{})
	for range 2 {
		call(s, a, "create_room", map[string]any{})
		call(s, a, "leave_room", map[string]any{})
	}
	if payload(call(s, a, "create_room", map[string]any{})[0])["code"] != "rate_limited" {
		t.Fatal("create limit bypass")
	}
	s.remove(b)
	advance(16 * time.Minute)
	s.sweep()
	if _, ok := s.ips["b"]; ok {
		t.Fatal("IP bucket retained")
	}
}
func TestMetricsDedupAndReceiverPrecedence(t *testing.T) {
	s, _ := fixture(t)
	a, b := fakeClient(s, "a"), fakeClient(s, "b")
	code := payload(call(s, a, "create_room", map[string]any{})[0])["code"]
	ds := call(s, b, "join_room", map[string]any{"code": code})
	pending := payload(ds[1])["pending_id"]
	call(s, a, "confirm_join", map[string]any{"pending_id": pending})
	eventID := "00000000-0000-4000-8000-000000000001"
	report := func(c *client, kind, outcome string) {
		p := map[string]any{"event_kind": kind, "event_id": eventID, "transfer_id": 1}
		if outcome != "" {
			p["outcome"] = outcome
		}
		if got := call(s, c, "metrics_report", p); len(got) > 0 {
			t.Fatal(string(got[0].data))
		}
	}
	report(a, "file_terminal", "failed")
	report(b, "file_accepted", "")
	report(b, "file_accepted", "")
	report(b, "file_terminal", "completed")
	report(a, "file_terminal", "failed")
	call(s, a, "leave_room", map[string]any{})
	st := s.Snapshot()
	if st.Accepted != 1 || st.Completed != 1 || st.Failed != 0 || st.Pending != 0 {
		t.Fatal(st)
	}
}
func TestTURNCredentialAndConfig(t *testing.T) {
	if got := turnCredential("test-secret", "1234567890:test"); got != "NabF62fm/09EyxauvJLTLwIIFpg=" {
		t.Fatalf("credential vector: %s", got)
	}
	t.Setenv("PUBLIC_ORIGIN", "https://files.example")
	t.Setenv("TURN_URLS", "turn:turn.example:3478?transport=udp")
	t.Setenv("TURN_SECRET", "short")
	if _, e := ConfigFromEnv(); e == nil {
		t.Fatal("short secret accepted")
	}
	t.Setenv("TURN_SECRET", strings.Repeat("x", 32))
	if _, e := ConfigFromEnv(); e != nil {
		t.Fatal(e)
	}
	t.Setenv("PUBLIC_ORIGIN", "http://evil.example")
	if _, e := ConfigFromEnv(); e == nil {
		t.Fatal("insecure origin accepted")
	}
}
