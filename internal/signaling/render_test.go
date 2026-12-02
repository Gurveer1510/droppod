package signaling

import (
	"net/http/httptest"
	"testing"
)

func renderConfig(t *testing.T) Config {
	t.Helper()
	t.Setenv("RENDER", "true")
	t.Setenv("RENDER_EXTERNAL_URL", "https://dropfile-demo.onrender.com")
	t.Setenv("PUBLIC_ORIGIN", "")
	t.Setenv("TRUSTED_PROXIES", "")
	t.Setenv("PROXY_IP_HEADER", "")
	c, e := ConfigFromEnv()
	if e != nil {
		t.Fatal(e)
	}
	return c
}
func TestRenderCanonicalOriginAndTrustedIngress(t *testing.T) {
	c := renderConfig(t)
	if c.Origin != "https://dropfile-demo.onrender.com" || c.ProxyIPHeader != "CF-Connecting-IP" || !c.RequireForwardedIP {
		t.Fatal(c.Origin, c.ProxyIPHeader, c.RequireForwardedIP)
	}
	s, _ := testServer(t, c)
	r := httptest.NewRequest("GET", "/ws", nil)
	r.RemoteAddr = "10.22.3.4:1234"
	r.Header.Set("CF-Connecting-IP", "203.0.113.19")
	r.Header.Set("X-Forwarded-For", "198.51.100.1, 10.22.3.3")
	if got := s.clientIP(r); got != "203.0.113.19" {
		t.Fatal("wrong client address", got)
	}
	r.RemoteAddr = "198.51.100.2:1234"
	if got := s.clientIP(r); got != "unknown" {
		t.Fatal("untrusted forwarded address", got)
	}
	r.RemoteAddr = "10.22.3.4:1234"
	r.Header.Del("CF-Connecting-IP")
	if got := s.clientIP(r); got != "unknown" || networkKey(got) != "" {
		t.Fatal("missing header grouped visitors", got)
	}
	r.Header.Set("CF-Connecting-IP", "203.0.113.19, 203.0.113.20")
	if got := s.clientIP(r); got != "unknown" {
		t.Fatal("ambiguous header accepted", got)
	}
}
func TestRenderExplicitConfigurationWins(t *testing.T) {
	renderConfig(t)
	t.Setenv("PUBLIC_ORIGIN", "https://files.example.com")
	t.Setenv("TRUSTED_PROXIES", "10.22.3.4/32")
	t.Setenv("PROXY_IP_HEADER", "X-Real-IP")
	c, e := ConfigFromEnv()
	if e != nil || c.Origin != "https://files.example.com" || c.ProxyIPHeader != "X-Real-IP" || len(c.TrustedProxies) != 1 {
		t.Fatal(c.Origin, c.ProxyIPHeader, e)
	}
}
