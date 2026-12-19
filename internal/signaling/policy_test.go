package signaling

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func TestCodeZerosCollisionsAndRandomFailure(t *testing.T) {
	s, _ := fixture(t)
	calls := 0
	s.config.CodeGenerator = func() (string, error) { calls++; return "000000", nil }
	a, b := fakeClient(s, "a"), fakeClient(s, "b")
	if p := payload(call(s, a, "create_room", map[string]any{})[0]); p["code"] != "000000" {
		t.Fatal(p)
	}
	if p := payload(call(s, b, "create_room", map[string]any{})[0]); p["code"] != "capacity_reached" {
		t.Fatal(p)
	}
	if calls != 33 {
		t.Fatalf("unbounded collision retries: %d", calls)
	}
	s.config.CodeGenerator = func() (string, error) { return "", errors.New("randomness failed") }
	if p := payload(call(s, b, "create_room", map[string]any{})[0]); p["code"] != "capacity_reached" {
		t.Fatal(p)
	}
	if s.Snapshot().Rooms != 1 {
		t.Fatal("created room after entropy failure")
	}
}
func TestCredentialRatesAndCandidateBudget(t *testing.T) {
	s, advance := fixture(t)
	s.config.TURNURLs = []string{"turn:turn.example:3478"}
	s.config.TURNSecret = strings.Repeat("s", 32)
	a, b := fakeClient(s, "a"), fakeClient(s, "b")
	code := payload(call(s, a, "create_room", map[string]any{})[0])["code"]
	ds := call(s, b, "join_room", map[string]any{"code": code})
	call(s, a, "confirm_join", map[string]any{"pending_id": payload(ds[1])["pending_id"]})
	p := payload(call(s, a, "ice_config_request", map[string]any{})[0])
	servers := p["ice_servers"].([]any)
	turn := servers[0].(map[string]any)
	user := turn["username"].(string)
	if turn["credential"] != turnCredential(s.config.TURNSecret, user) || strings.HasSuffix(user, ":"+a.id) {
		t.Fatal("bad/private TURN identity")
	}
	if payload(call(s, a, "ice_config_request", map[string]any{})[0])["code"] != "rate_limited" {
		t.Fatal("issuance throttle bypass")
	}
	advance(30 * time.Second)
	call(s, a, "ice_config_request", map[string]any{})
	advance(30 * time.Second)
	if payload(call(s, a, "ice_config_request", map[string]any{})[0])["code"] != "rate_limited" {
		t.Fatal("issuance cap bypass")
	}
	id := "00000000-0000-4000-8000-000000000001"
	call(s, a, "offer", map[string]any{"attempt_id": id, "description": map[string]string{"type": "offer", "sdp": "test"}})
	for range MaxCandidates {
		d := call(s, a, "ice_candidate", map[string]any{"attempt_id": id, "candidate": nil})
		var r response
		if e := decode(d[0].data, &r); e != nil {
			t.Fatal(e)
		}
		if r.Type != "ice_candidate" {
			t.Fatal(r)
		}
	}
	if payload(call(s, a, "ice_candidate", map[string]any{"attempt_id": id, "candidate": nil})[0])["code"] != "invalid_state" {
		t.Fatal("candidate cap bypass")
	}
}
func TestBounded25RoomLoadAndCleanup(t *testing.T) {
	cfg := DefaultConfig()
	cfg.MaxPerIP = 100
	_, proxy, _ := net.ParseCIDR("127.0.0.1/32")
	cfg.TrustedProxies = []*net.IPNet{proxy}
	s, h := testServer(t, cfg)
	dialIP := func(ip string) *websocket.Conn {
		c, _, e := websocket.Dial(t.Context(), "ws"+strings.TrimPrefix(h.URL, "http"), &websocket.DialOptions{HTTPHeader: http.Header{"Origin": []string{cfg.Origin}, "X-Real-IP": []string{ip}}})
		if e != nil {
			t.Fatal(e)
		}
		t.Cleanup(func() { c.CloseNow() })
		read(t, c)
		return c
	}
	for i := range 25 {
		a, b := dialIP(fmt.Sprintf("198.18.0.%d", i*2+1)), dialIP(fmt.Sprintf("198.18.0.%d", i*2+2))
		send(t, a, "create_room", map[string]any{})
		code := read(t, a).Payload["code"]
		send(t, b, "join_room", map[string]any{"code": code})
		read(t, b)
		p := read(t, a).Payload
		send(t, a, "confirm_join", map[string]any{"pending_id": p["pending_id"]})
		if read(t, a).Type != "paired" || read(t, b).Type != "paired" {
			t.Fatal("pair failed")
		}
	}
	if st := s.Snapshot(); st.Rooms != 25 || st.Connections != 50 || st.Paired != 25 {
		t.Fatal(st)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	if e := s.Shutdown(ctx); e != nil {
		t.Fatal(e)
	}
	if st := s.Snapshot(); st.Rooms != 0 || st.Connections != 0 {
		t.Fatal(st)
	}
}
func TestIPAndConnectionCaps(t *testing.T) {
	cfg := DefaultConfig()
	cfg.MaxPerIP = 1
	cfg.MaxIPBuckets = 1
	_, h := testServer(t, cfg)
	dial(t, h)
	c, r, e := websocket.Dial(t.Context(), "ws"+strings.TrimPrefix(h.URL, "http"), &websocket.DialOptions{HTTPHeader: http.Header{"Origin": []string{cfg.Origin}, "X-Real-IP": []string{"forged"}}})
	if c != nil {
		c.CloseNow()
	}
	if e == nil || r.StatusCode != 429 {
		t.Fatal("IP/connection cap bypass")
	}
}

func TestInlineICEAfterApproval(t *testing.T) {
	s, _ := fixture(t)
	s.config.TURNURLs = []string{"turn:turn.example:3478"}
	s.config.TURNSecret = strings.Repeat("s", 32)
	host, guest := fakeClient(s, "host"), fakeClient(s, "guest")
	host.inlineICE = true
	code := payload(call(s, host, "create_room", map[string]any{})[0])["code"]
	ds := call(s, guest, "join_room", map[string]any{"code": code})
	if payload(ds[1])["ice_config"] != nil || payload(call(s, host, "ice_config_request", map[string]any{})[0])["code"] != "not_authorized" {
		t.Fatal("credentials issued before approval")
	}
	pair := call(s, host, "confirm_join", map[string]any{"pending_id": payload(ds[1])["pending_id"]})
	cfg := payload(pair[0])["ice_config"].(map[string]any)
	if cfg["relay_available"] != true || payload(pair[1])["ice_config"] != nil {
		t.Fatal("wrong ICE opt-in")
	}
	if payload(call(s, host, "ice_config_request", map[string]any{})[0])["code"] != "rate_limited" {
		t.Fatal("inline issuance bypassed throttle")
	}
	if payload(call(s, guest, "ice_config_request", map[string]any{})[0])["ice_servers"] == nil {
		t.Fatal("legacy client could not request ICE")
	}
}
