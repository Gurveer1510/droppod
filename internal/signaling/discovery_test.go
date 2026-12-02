package signaling

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func nearbyClient(s *Server, id, address string) *client {
	c := fakeClient(s, id)
	s.mu.Lock()
	c.network = networkKey(address)
	s.mu.Unlock()
	call(s, c, "set_presence", map[string]any{"name": id, "kind": "computer", "visible": true})
	return c
}
func listing(t *testing.T, s *Server, c *client) deviceList {
	t.Helper()
	ds := call(s, c, "discover_devices", map[string]any{})
	var response struct {
		Type    string     `json:"type"`
		Payload deviceList `json:"payload"`
	}
	if e := json.Unmarshal(ds[0].data, &response); e != nil || response.Type != "device_list" {
		t.Fatalf("bad list %s: %v", ds[0].data, e)
	}
	return response.Payload
}
func TestDiscoveryNetworkHints(t *testing.T) {
	for _, tc := range []struct {
		a, b string
		same bool
	}{{"192.168.1.2", "192.168.1.99", true}, {"192.168.1.2", "192.168.2.2", false}, {"203.0.113.1", "203.0.113.1", true}, {"203.0.113.1", "203.0.113.2", false}, {"2001:db8:1:2::1", "2001:db8:1:2::abc", true}, {"2001:db8:1:2::1", "2001:db8:1:3::1", false}, {"127.0.0.1", "::1", true}, {"::ffff:203.0.113.1", "203.0.113.1", true}} {
		if (networkKey(tc.a) == networkKey(tc.b)) != tc.same {
			t.Fatal(tc)
		}
	}
	s, _ := fixture(t)
	a := nearbyClient(s, "Laptop", "203.0.113.1")
	b := nearbyClient(s, "Phone", "203.0.113.1")
	outside := nearbyClient(s, "Outside", "203.0.113.2")
	list := listing(t, s, a)
	if len(list.Devices) != 1 || list.Devices[0].ID != b.discoveryID || list.Self.ID != a.discoveryID {
		t.Fatal(list)
	}
	if len(listing(t, s, outside).Devices) != 0 {
		t.Fatal("cross-network discovery")
	}
	raw, _ := json.Marshal(list)
	if strings.Contains(string(raw), "203.0.113") || strings.Contains(string(raw), `"ip"`) {
		t.Fatal("network addresses leaked")
	}
	if got := payload(call(s, outside, "connect_device", map[string]any{"device_id": b.discoveryID})[0])["code"]; got != "room_unavailable" {
		t.Fatal("cross-network connection permitted", got)
	}
}
func TestDiscoveryConsentAndPendingOwnership(t *testing.T) {
	s, _ := fixture(t)
	a := nearbyClient(s, "Laptop", "192.168.1.1")
	b := nearbyClient(s, "Phone", "192.168.1.2")
	third := nearbyClient(s, "Third", "192.168.1.3")
	ds := call(s, a, "connect_device", map[string]any{"device_id": b.discoveryID})
	if len(ds) != 2 {
		t.Fatal(ds)
	}
	pending := payload(ds[1])["pending_id"]
	if payload(call(s, third, "accept_device", map[string]any{"pending_id": pending})[0])["code"] != "not_authorized" {
		t.Fatal("third peer accepted")
	}
	if payload(call(s, a, "confirm_join", map[string]any{"pending_id": pending})[0])["code"] != "not_authorized" {
		t.Fatal("sender bypassed receiver approval")
	}
	paired := call(s, b, "accept_device", map[string]any{"pending_id": pending})
	if len(paired) != 2 || payload(paired[0])["role"] != "host" || payload(paired[1])["role"] != "guest" || payload(paired[0])["phrase"] != payload(paired[1])["phrase"] {
		t.Fatal("roles/phrase", paired)
	}
	if len(listing(t, s, third).Devices) != 0 {
		t.Fatal("busy peers remained discoverable")
	}
	call(s, a, "leave_room", map[string]any{})
	if len(listing(t, s, third).Devices) != 2 {
		t.Fatal("released peers did not return")
	}
}
func TestDiscoveryExpiryOptOutAndJoinRace(t *testing.T) {
	s, advance := fixture(t)
	a := nearbyClient(s, "A", "203.0.113.1")
	b := nearbyClient(s, "B", "203.0.113.1")
	c := nearbyClient(s, "C", "203.0.113.1")
	call(s, b, "set_presence", map[string]any{"name": "B", "kind": "phone", "visible": false})
	if len(listing(t, s, a).Devices) != 1 {
		t.Fatal("opt out ignored")
	}
	if payload(call(s, a, "connect_device", map[string]any{"device_id": b.discoveryID})[0])["code"] != "room_unavailable" {
		t.Fatal("hidden device addressable")
	}
	call(s, b, "set_presence", map[string]any{"name": "B", "kind": "phone", "visible": true})
	var wins atomic.Int32
	var wg sync.WaitGroup
	for _, who := range []*client{a, c} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if len(call(s, who, "connect_device", map[string]any{"device_id": b.discoveryID})) == 2 {
				wins.Add(1)
			}
		}()
	}
	wg.Wait()
	if wins.Load() != 1 {
		t.Fatal("request race", wins.Load())
	}
	advance(31 * time.Second)
	s.sweep()
	if s.Snapshot().Rooms != 0 {
		t.Fatal("expired request retained")
	}
	advance(presenceTTL)
	if len(listing(t, s, a).Devices) != 0 {
		t.Fatal("stale presence visible")
	}
}
func TestDiscoveryMetadataAndCap(t *testing.T) {
	s, _ := fixture(t)
	a := nearbyClient(s, "A", "203.0.113.1")
	for _, p := range []map[string]any{{"name": "<img>", "kind": "computer", "visible": true}, {"name": "A", "kind": "car", "visible": true}, {"name": "A", "kind": "phone"}, {"name": strings.Repeat("a", 33), "kind": "phone", "visible": true}, {"name": "A", "kind": "phone", "visible": true, "network": "forged"}} {
		if payload(call(s, a, "set_presence", p)[0])["code"] != "invalid_message" {
			t.Fatal("invalid metadata accepted")
		}
	}
	for i := range 30 {
		nearbyClient(s, "Peer"+strings.Repeat("a", i), "203.0.113.1")
	}
	list := listing(t, s, a)
	if len(list.Devices) != 24 || !list.Truncated {
		t.Fatal("unbounded list", len(list.Devices))
	}
}
func TestNgrokProxyUsesOnlyTrustedLastForwardedAddress(t *testing.T) {
	t.Setenv("PUBLIC_ORIGIN", "https://test.ngrok-free.dev")
	t.Setenv("TRUSTED_PROXIES", "")
	t.Setenv("PROXY_IP_HEADER", "")
	cfg, e := ConfigFromEnv()
	if e != nil {
		t.Fatal(e)
	}
	s, _ := testServer(t, cfg)
	r := httptest.NewRequest("GET", "/ws", nil)
	r.RemoteAddr = "127.0.0.1:12345"
	r.Header.Add("X-Forwarded-For", "198.51.100.55")
	r.Header.Add("X-Forwarded-For", "203.0.113.8")
	r.Header.Set("X-Real-IP", "192.168.1.1")
	if got := s.clientIP(r); got != "203.0.113.8" {
		t.Fatal("forged/header ordering", got)
	}
	r.RemoteAddr = "198.51.100.3:4567"
	if got := s.clientIP(r); got != "198.51.100.3" {
		t.Fatal("untrusted proxy accepted", got)
	}
	t.Setenv("PUBLIC_ORIGIN", "https://test.ngrok-free.dev.evil.example")
	cfg, e = ConfigFromEnv()
	if e != nil || len(cfg.TrustedProxies) != 0 {
		t.Fatal("lookalike proxy origin trusted")
	}
}
