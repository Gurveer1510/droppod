package signaling

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	SignalLimit   = 64 * 1024
	QueueSize     = 32
	MaxSDP        = 48 * 1024
	MaxCandidates = 256
)

type Config struct {
	Origin                                           string
	AllowMissingOrigin                               bool // Explicit opt-in for non-browser tests/tools only.
	MaxRooms, MaxConnections, MaxPerIP, MaxIPBuckets int
	IdleTTL, AbsoluteTTL, PendingTTL                 time.Duration
	STUNURLs, TURNURLs                               []string
	TURNSecret                                       string
	TrustedProxies                                   []*net.IPNet
	ProxyIPHeader                                    string
	RequireForwardedIP                               bool
	Now                                              func() time.Time
	CodeGenerator                                    func() (string, error)
}

func DefaultConfig() Config {
	return Config{Origin: "http://localhost:8080", MaxRooms: 100, MaxConnections: 200, MaxPerIP: 10, MaxIPBuckets: 10000, IdleTTL: 10 * time.Minute, AbsoluteTTL: time.Hour, PendingTTL: 30 * time.Second, ProxyIPHeader: "X-Real-IP", Now: time.Now, CodeGenerator: generateCode}
}
func generateCode() (string, error) {
	n, e := rand.Int(rand.Reader, big.NewInt(1000000))
	if e != nil {
		return "", e
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}
func ConfigFromEnv() (Config, error) {
	c := DefaultConfig()
	if v := os.Getenv("PUBLIC_ORIGIN"); v != "" {
		c.Origin = v
	} else if os.Getenv("RENDER") == "true" && os.Getenv("RENDER_EXTERNAL_URL") != "" {
		c.Origin = os.Getenv("RENDER_EXTERNAL_URL")
	}
	u, e := url.Parse(c.Origin)
	if e != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Path != "" {
		return c, errors.New("PUBLIC_ORIGIN must be an exact http(s) origin without a path")
	}
	if u.Scheme == "http" && u.Hostname() != "localhost" && u.Hostname() != "127.0.0.1" && u.Hostname() != "::1" {
		return c, errors.New("public origins require HTTPS")
	}
	for key, dst := range map[string]*int{"MAX_ROOMS": &c.MaxRooms, "MAX_CONNECTIONS": &c.MaxConnections, "MAX_PER_IP": &c.MaxPerIP} {
		if v := os.Getenv(key); v != "" {
			n, err := strconv.Atoi(v)
			if err != nil || n < 1 || n > 10000 {
				return c, fmt.Errorf("invalid %s", key)
			}
			*dst = n
		}
	}
	for _, v := range splitEnv("TRUSTED_PROXIES") {
		_, network, err := net.ParseCIDR(v)
		if err != nil {
			return c, errors.New("invalid TRUSTED_PROXIES CIDR")
		}
		c.TrustedProxies = append(c.TrustedProxies, network)
	}
	if header := os.Getenv("PROXY_IP_HEADER"); header != "" {
		switch strings.ToLower(header) {
		case "x-real-ip":
			c.ProxyIPHeader = "X-Real-IP"
		case "x-forwarded-for":
			c.ProxyIPHeader = "X-Forwarded-For"
		case "cf-connecting-ip":
			c.ProxyIPHeader = "CF-Connecting-IP"
		default:
			return c, errors.New("PROXY_IP_HEADER must be X-Real-IP, X-Forwarded-For or CF-Connecting-IP")
		}
	}
	// ngrok appends the authentic client address to XFF. Trust only its local
	// agent hop, and only when a canonical ngrok origin is explicitly configured.
	if os.Getenv("TRUSTED_PROXIES") == "" && isNgrokHost(u.Hostname()) {
		for _, cidr := range []string{"127.0.0.1/32", "::1/128"} {
			_, network, _ := net.ParseCIDR(cidr)
			c.TrustedProxies = append(c.TrustedProxies, network)
		}
		if os.Getenv("PROXY_IP_HEADER") == "" {
			c.ProxyIPHeader = "X-Forwarded-For"
		}
	}
	// Render's public app port is reachable through its managed ingress, not
	// directly from the internet. Use the edge's canonical client header only
	// from internal/loopback hops. Unknown/missing forwarding fails closed for
	// discovery instead of grouping every visitor under a load-balancer IP.
	if os.Getenv("RENDER") == "true" {
		c.RequireForwardedIP = true
		if os.Getenv("PROXY_IP_HEADER") == "" {
			c.ProxyIPHeader = "CF-Connecting-IP"
		}
		if os.Getenv("TRUSTED_PROXIES") == "" {
			c.TrustedProxies = nil
			for _, cidr := range []string{"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "fc00::/7", "127.0.0.1/32", "::1/128"} {
				_, network, _ := net.ParseCIDR(cidr)
				c.TrustedProxies = append(c.TrustedProxies, network)
			}
		}
	}
	c.STUNURLs = splitEnv("STUN_URLS")
	c.TURNURLs = splitEnv("TURN_URLS")
	c.TURNSecret = os.Getenv("TURN_SECRET")
	if path := os.Getenv("TURN_SECRET_FILE"); path != "" {
		b, err := os.ReadFile(path)
		if err != nil {
			return c, errors.New("cannot read TURN secret file")
		}
		c.TURNSecret = strings.TrimSpace(string(b))
	}
	if len(c.TURNURLs) > 0 && len(c.TURNSecret) < 32 {
		return c, errors.New("TURN requires a secret of at least 32 bytes")
	}
	for _, v := range c.STUNURLs {
		if !validICEURL(v, "stun:", "stuns:") {
			return c, errors.New("invalid STUN URL")
		}
	}
	for _, v := range c.TURNURLs {
		if !validICEURL(v, "turn:", "turns:") {
			return c, errors.New("invalid TURN URL")
		}
	}
	return c, nil
}
func isNgrokHost(host string) bool {
	for _, suffix := range []string{".ngrok-free.dev", ".ngrok-free.app", ".ngrok.app", ".ngrok.io"} {
		if strings.HasSuffix(strings.ToLower(host), suffix) {
			return true
		}
	}
	return false
}
func splitEnv(k string) []string {
	var out []string
	for _, v := range strings.Split(os.Getenv(k), ",") {
		if v = strings.TrimSpace(v); v != "" {
			out = append(out, v)
		}
	}
	return out
}
func validICEURL(v string, ps ...string) bool {
	for _, p := range ps {
		if strings.HasPrefix(v, p) && len(v) > len(p) && !strings.ContainsAny(v, " \r\n@/#") {
			return true
		}
	}
	return false
}
func randomID() string {
	b := make([]byte, 16)
	if _, e := rand.Read(b); e != nil {
		panic("system randomness unavailable")
	}
	return hex.EncodeToString(b)
}
func turnCredential(secret, user string) string {
	h := hmac.New(sha1.New, []byte(secret))
	h.Write([]byte(user))
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

type bucket struct {
	tokens float64
	at     time.Time
}

func (b *bucket) take(now time.Time, rate, burst float64) bool {
	if b.at.IsZero() {
		b.tokens = burst
	} else {
		b.tokens = min(burst, b.tokens+max(0, now.Sub(b.at).Seconds())*rate)
	}
	b.at = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

type ipLimit struct {
	create, join bucket
	seen         time.Time
	active       int
}
