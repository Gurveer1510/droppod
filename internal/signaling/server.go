// Package signaling owns temporary identities, pairing and message delivery.
// File metadata and file bytes never travel through this service.
package signaling

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
)

type client struct {
	inlineICE                        bool
	id, ip, room                     string
	conn                             *websocket.Conn
	ctx                              context.Context
	cancel                           context.CancelFunc
	out                              chan []byte
	rate                             bucket
	discoveryID, name, kind, network string
	visible                          bool
	seen                             time.Time
	discoveryLast                    string
}
type delivery struct {
	to   *client
	data []byte
}
type Server struct {
	ctx            context.Context
	cancel         context.CancelFunc
	config         Config
	mu             sync.Mutex
	operations     sync.Mutex // Orders state transitions with their nonblocking deliveries.
	stopping       bool
	wg             sync.WaitGroup
	done           chan struct{}
	clients        map[string]*client
	rooms          map[string]*room
	codes, invites map[string]string
	ips            map[string]*ipLimit
	stats          Stats
}

func NewServer(parent context.Context) *Server { return NewServerWithConfig(parent, DefaultConfig()) }
func NewServerWithConfig(parent context.Context, cfg Config) *Server {
	ctx, cancel := context.WithCancel(parent)
	s := &Server{ctx: ctx, cancel: cancel, config: cfg, done: make(chan struct{}), clients: map[string]*client{}, rooms: map[string]*room{}, codes: map[string]string{}, invites: map[string]string{}, ips: map[string]*ipLimit{}}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		t := time.NewTicker(time.Second)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				s.sweep()
			}
		}
	}()
	return s
}
func (s *Server) clientIP(r *http.Request) string {
	host, _, e := net.SplitHostPort(r.RemoteAddr)
	if e != nil {
		host = r.RemoteAddr
	}
	ip := net.ParseIP(host)
	for _, network := range s.config.TrustedProxies {
		if network.Contains(ip) {
			header := s.config.ProxyIPHeader
			if header == "" {
				header = "X-Real-IP"
			}
			value := strings.Join(r.Header.Values(header), ",")
			if header == "X-Forwarded-For" {
				parts := strings.Split(value, ",")
				value = parts[len(parts)-1]
			}
			v := net.ParseIP(strings.TrimSpace(value))
			if v != nil {
				return v.String()
			}
			if s.config.RequireForwardedIP {
				return "unknown"
			}
		}
	}
	if s.config.RequireForwardedIP {
		return "unknown"
	}
	if ip != nil {
		return ip.String()
	}
	return "unknown"
}
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	origin := r.Header.Get("Origin")
	if (origin == "" && !s.config.AllowMissingOrigin) || (origin != "" && origin != s.config.Origin) {
		http.Error(w, "origin denied", 403)
		return
	}
	ip := s.clientIP(r)
	now := s.config.Now()
	s.mu.Lock()
	if s.stopping || s.ctx.Err() != nil {
		s.mu.Unlock()
		http.Error(w, "server is stopping", 503)
		return
	}
	lim := s.ips[ip]
	if lim == nil {
		if len(s.ips) >= s.config.MaxIPBuckets {
			s.mu.Unlock()
			http.Error(w, "capacity reached", 503)
			return
		}
		lim = &ipLimit{}
		s.ips[ip] = lim
	}
	if len(s.clients) >= s.config.MaxConnections || lim.active >= s.config.MaxPerIP {
		s.mu.Unlock()
		http.Error(w, "capacity reached", 429)
		return
	}
	ctx, cancel := context.WithCancel(s.ctx)
	c := &client{inlineICE: r.URL.Query().Get("ice") == "inline", id: randomID(), ip: ip, ctx: ctx, cancel: cancel, out: make(chan []byte, QueueSize), discoveryID: randomID(), network: networkKey(ip)}
	lim.active++
	lim.seen = now
	s.clients[c.id] = c
	s.wg.Add(1)
	s.mu.Unlock()
	defer s.wg.Done()
	defer cancel()
	defer s.remove(c)
	// Exact Origin was validated against configuration above, independently of Host.
	conn, e := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true, CompressionMode: websocket.CompressionDisabled})
	if e != nil {
		return
	}
	c.conn = conn
	defer conn.CloseNow()
	conn.SetReadLimit(SignalLimit)
	writerDone := make(chan struct{})
	go func() {
		defer close(writerDone)
		defer cancel()
		for {
			select {
			case <-ctx.Done():
				return
			case data := <-c.out:
				writeCtx, stop := context.WithTimeout(ctx, 5*time.Second)
				err := conn.Write(writeCtx, websocket.MessageText, data)
				stop()
				if err != nil {
					return
				}
			}
		}
	}()
	defer func() { cancel(); conn.CloseNow(); <-writerDone }()
	s.dispatch([]delivery{event(c, "hello", "", map[string]any{"client_id": c.id, "policy_version": 1})})
	for {
		typ, data, err := conn.Read(ctx)
		if err != nil {
			return
		}
		if typ != websocket.MessageText {
			conn.Close(websocket.StatusUnsupportedData, "text messages only")
			return
		}
		s.mu.Lock()
		allowed := c.rate.take(s.config.Now(), 20, 40)
		s.mu.Unlock()
		if !allowed {
			return
		}
		s.operations.Lock()
		s.dispatch(s.handle(c, data))
		s.operations.Unlock()
	}
}
func event(c *client, typ, req string, payload any) delivery {
	b, _ := json.Marshal(struct {
		V       int    `json:"v"`
		Type    string `json:"type"`
		Request string `json:"request_id,omitempty"`
		Payload any    `json:"payload"`
	}{1, typ, req, payload})
	return delivery{c, b}
}
func failure(c *client, req, code string) delivery {
	return event(c, "error", req, map[string]string{"code": code, "message": strings.ReplaceAll(code, "_", " ")})
}

// Queues are never closed. Cancellation stops producers and the single writer.
func (s *Server) dispatch(ds []delivery) {
	for _, d := range ds {
		if d.to == nil {
			continue
		}
		select {
		case <-d.to.ctx.Done():
		case d.to.out <- d.data:
		default:
			d.to.cancel()
		}
	}
}
func (s *Server) remove(c *client) {
	s.operations.Lock()
	defer s.operations.Unlock()
	s.mu.Lock()
	var ds []delivery
	if r := s.rooms[c.room]; r != nil {
		if r.pending == c.id && !r.discovered {
			ds = s.rejectPending(r, "disconnected")
		} else {
			ds = s.closeRoom(r, "peer_left", "disconnected")
		}
	}
	delete(s.clients, c.id)
	if l := s.ips[c.ip]; l != nil {
		l.active--
		l.seen = s.config.Now()
	}
	s.mu.Unlock()
	s.dispatch(ds)
}
func (s *Server) Shutdown(ctx context.Context) error {
	s.mu.Lock()
	if !s.stopping {
		s.stopping = true
		s.cancel()
		for _, c := range s.clients {
			c.cancel()
		}
		go func() { s.wg.Wait(); close(s.done) }()
	}
	s.mu.Unlock()
	select {
	case <-s.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
func (s *Server) sweep() {
	s.operations.Lock()
	defer s.operations.Unlock()
	s.mu.Lock()
	now := s.config.Now()
	var ds []delivery
	for _, r := range s.rooms {
		if !now.Before(r.created.Add(s.config.AbsoluteTTL)) || !now.Before(r.active.Add(s.config.IdleTTL)) {
			ds = append(ds, s.closeRoom(r, "room_expired", "expired")...)
		} else if r.pending != "" && !now.Before(r.pendingUntil) {
			if r.discovered {
				ds = append(ds, s.closeRoom(r, "peer_left", "confirmation_timeout")...)
			} else {
				ds = append(ds, s.rejectPending(r, "confirmation_timeout")...)
			}
		}
	}
	for ip, l := range s.ips {
		if l.active == 0 && now.Sub(l.seen) > 15*time.Minute {
			delete(s.ips, ip)
		}
	}
	ds = append(ds, s.discoveryUpdates(now)...)
	s.mu.Unlock()
	s.dispatch(ds)
}
func (s *Server) Snapshot() Stats {
	s.mu.Lock()
	defer s.mu.Unlock()
	st := s.stats
	st.Rooms = len(s.rooms)
	st.Connections = len(s.clients)
	for _, r := range s.rooms {
		for _, o := range r.ledger {
			if o.accepted {
				st.Pending++
			}
		}
	}
	return st
}
