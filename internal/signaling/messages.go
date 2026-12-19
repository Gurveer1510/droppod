package signaling

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"regexp"
	"strconv"
	"time"
)

type envelope struct {
	V       int             `json:"v"`
	Type    string          `json:"type"`
	Request string          `json:"request_id"`
	Payload json.RawMessage `json:"payload"`
}
type room struct {
	id, code, invite, host, guest, pending, pendingID, phrase, attempt string
	created, active, pendingUntil, offerAt                             time.Time
	answered                                                           bool
	candidates, issued                                                 map[string]int
	issuedAt, activityAt                                               map[string]time.Time
	joins                                                              bucket
	ledger                                                             map[string]*observation
	channelOpen                                                        bool
	discovered                                                         bool
}
type observation struct {
	transfer uint32
	accepted bool
	outcome  string
}
type Stats struct {
	Rooms           int    `json:"rooms"`
	Connections     int    `json:"connections"`
	Pending         int    `json:"pending_accepted"`
	PairingAttempts uint64 `json:"pairing_attempts"`
	Paired          uint64 `json:"paired_rooms"`
	ChannelOpen     uint64 `json:"channel_open_rooms"`
	Accepted        uint64 `json:"accepted"`
	Completed       uint64 `json:"completed"`
	Cancelled       uint64 `json:"cancelled"`
	Failed          uint64 `json:"failed"`
	Unknown         uint64 `json:"unknown"`
}

var correlation = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)
var uuid = regexp.MustCompile(`^[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}$`)

func decode(data []byte, v any) error {
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if e := d.Decode(v); e != nil {
		return e
	}
	if d.Decode(new(any)) != io.EOF {
		return errors.New("trailing JSON")
	}
	return nil
}
func empty(raw json.RawMessage) bool {
	var p struct{}
	return len(raw) > 0 && string(raw) != "null" && decode(raw, &p) == nil
}
func (s *Server) handle(c *client, data []byte) []delivery {
	var m envelope
	if decode(data, &m) != nil || !correlation.MatchString(m.Request) || len(m.Payload) == 0 || string(m.Payload) == "null" {
		return []delivery{failure(c, "", "invalid_message")}
	}
	if m.V != 1 {
		return []delivery{failure(c, m.Request, "unsupported_version")}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.config.Now()
	r := s.rooms[c.room]
	if r != nil && (!now.Before(r.created.Add(s.config.AbsoluteTTL)) || !now.Before(r.active.Add(s.config.IdleTTL))) {
		ds := s.closeRoom(r, "room_expired", "expired")
		return append(ds, failure(c, m.Request, "room_unavailable"))
	}
	fail := func(code string) []delivery { return []delivery{failure(c, m.Request, code)} }
	paired := r != nil && r.guest != "" && (c.id == r.host || c.id == r.guest)
	switch m.Type {
	case "set_presence", "discover_devices", "connect_device", "accept_device", "reject_device":
		return s.discoveryMessage(c, m, now)
	case "create_room":
		if !empty(m.Payload) {
			return fail("invalid_message")
		}
		if c.room != "" {
			return fail("invalid_state")
		}
		l := s.ips[c.ip]
		l.seen = now
		if !l.create.take(now, 3.0/60, 3) {
			return fail("rate_limited")
		}
		if len(s.rooms) >= s.config.MaxRooms {
			return fail("capacity_reached")
		}
		code := ""
		for range 32 {
			v, e := s.config.CodeGenerator()
			if e != nil {
				return fail("capacity_reached")
			}
			if s.codes[v] == "" {
				code = v
				break
			}
		}
		if code == "" {
			return fail("capacity_reached")
		}
		r = &room{id: randomID(), code: code, invite: randomID(), host: c.id, created: now, active: now, candidates: map[string]int{}, issued: map[string]int{}, issuedAt: map[string]time.Time{}, activityAt: map[string]time.Time{}, ledger: map[string]*observation{}}
		s.rooms[r.id] = r
		s.codes[code] = r.id
		s.invites[r.invite] = r.id
		c.room = r.id
		return []delivery{event(c, "room_created", m.Request, map[string]any{"room_id": r.id, "code": code, "invite_token": r.invite, "expires_at": now.Add(s.config.IdleTTL).Unix()})}
	case "join_room":
		var p struct {
			Code   string `json:"code"`
			Invite string `json:"invite_token"`
		}
		if decode(m.Payload, &p) != nil || (p.Code == "") == (p.Invite == "") || len(p.Code) > 6 || len(p.Invite) > 64 {
			return fail("invalid_message")
		}
		if c.room != "" {
			return fail("invalid_state")
		}
		s.stats.PairingAttempts++
		l := s.ips[c.ip]
		l.seen = now
		if !l.join.take(now, 5.0/60, 5) {
			return fail("rate_limited")
		}
		id := s.codes[p.Code]
		if p.Invite != "" {
			id = s.invites[p.Invite]
		}
		r = s.rooms[id]
		if r == nil || r.guest != "" || r.pending != "" || !now.Before(r.active.Add(s.config.IdleTTL)) || !now.Before(r.created.Add(s.config.AbsoluteTTL)) {
			return fail("room_unavailable")
		}
		if !r.joins.take(now, 20.0/60, 20) {
			return fail("room_unavailable")
		}
		r.pending = c.id
		r.pendingID = randomID()
		r.pendingUntil = now.Add(s.config.PendingTTL)
		c.room = r.id
		return []delivery{event(c, "join_pending", m.Request, map[string]any{"expires_at": r.pendingUntil.Unix()}), event(s.clients[r.host], "join_requested", "", map[string]string{"pending_id": r.pendingID})}
	case "confirm_join", "reject_join":
		var p struct {
			Pending string `json:"pending_id"`
		}
		if decode(m.Payload, &p) != nil || p.Pending == "" {
			return fail("invalid_message")
		}
		if r == nil || r.discovered || r.host != c.id || r.pending == "" || p.Pending != r.pendingID {
			return fail("not_authorized")
		}
		if !now.Before(r.pendingUntil) {
			return s.rejectPending(r, "confirmation_timeout")
		}
		if m.Type == "reject_join" {
			return s.rejectPending(r, "rejected")
		}
		return s.pairRoom(r, c, m.Request, now)
	case "leave_room":
		if !empty(m.Payload) {
			return fail("invalid_message")
		}
		if r == nil {
			return fail("invalid_state")
		}
		return s.closeRoom(r, "peer_left", "left")
	case "room_activity":
		if !empty(m.Payload) {
			return fail("invalid_message")
		}
		if !paired {
			return fail("not_authorized")
		}
		if now.Sub(r.activityAt[c.id]) >= 15*time.Second {
			r.active = now
			r.activityAt[c.id] = now
		}
		return nil
	case "ice_config_request":
		if !empty(m.Payload) {
			return fail("invalid_message")
		}
		if !paired {
			return fail("not_authorized")
		}
		if r.issued[c.id] >= 2 || (!r.issuedAt[c.id].IsZero() && now.Sub(r.issuedAt[c.id]) < 30*time.Second) {
			return fail("rate_limited")
		}
		return []delivery{event(c, "ice_config", m.Request, s.issueICE(r, c, now))}
	case "offer", "answer":
		var p struct {
			Attempt     string `json:"attempt_id"`
			Description struct {
				Type string `json:"type"`
				SDP  string `json:"sdp"`
			} `json:"description"`
		}
		if decode(m.Payload, &p) != nil || !uuid.MatchString(p.Attempt) || p.Description.Type != m.Type || len(p.Description.SDP) == 0 || len(p.Description.SDP) > MaxSDP {
			return fail("invalid_message")
		}
		if !paired {
			return fail("not_authorized")
		}
		if m.Type == "offer" {
			if c.id != r.host || r.attempt != "" {
				return fail("invalid_state")
			}
			r.attempt = p.Attempt
			r.offerAt = now
		} else {
			if c.id != r.guest || r.attempt != p.Attempt || r.answered || now.Sub(r.offerAt) > 30*time.Second {
				return fail("invalid_state")
			}
			r.answered = true
		}
		return []delivery{event(s.other(r, c), m.Type, "", p)}
	case "ice_candidate":
		var p struct {
			Attempt   string          `json:"attempt_id"`
			Candidate json.RawMessage `json:"candidate"`
		}
		if decode(m.Payload, &p) != nil || !uuid.MatchString(p.Attempt) || len(p.Candidate) == 0 {
			return fail("invalid_message")
		}
		if string(p.Candidate) != "null" {
			var v struct {
				Candidate string  `json:"candidate"`
				Mid       *string `json:"sdpMid"`
				Line      *int    `json:"sdpMLineIndex"`
				Fragment  *string `json:"usernameFragment"`
			}
			if decode(p.Candidate, &v) != nil || len(v.Candidate) > 2048 || (v.Mid != nil && len(*v.Mid) > 256) || (v.Fragment != nil && len(*v.Fragment) > 256) || (v.Line != nil && (*v.Line < 0 || *v.Line > 65535)) {
				return fail("invalid_message")
			}
		}
		if !paired {
			return fail("not_authorized")
		}
		if p.Attempt != r.attempt || r.attempt == "" || r.candidates[c.id] >= MaxCandidates {
			return fail("invalid_state")
		}
		r.candidates[c.id]++
		return []delivery{event(s.other(r, c), m.Type, "", p)}
	case "metrics_report":
		if !paired {
			return fail("not_authorized")
		}
		return s.report(r, c, m)
	default:
		return fail("invalid_message")
	}
}
func (s *Server) other(r *room, c *client) *client {
	if c.id == r.host {
		return s.clients[r.guest]
	}
	return s.clients[r.host]
}
func confirmationPhrase() string {
	w := []string{"amber", "birch", "cloud", "coral", "dawn", "fern", "frost", "lake", "maple", "moon", "ocean", "pearl", "pine", "river", "sage", "star"}
	b := make([]byte, 4)
	if _, e := rand.Read(b); e != nil {
		panic("system randomness unavailable")
	}
	return w[int(b[0])%16] + " " + w[int(b[1])%16] + " " + w[int(b[2])%16] + " " + w[int(b[3])%16]
}
func (s *Server) rejectPending(r *room, reason string) []delivery {
	c := s.clients[r.pending]
	r.pending = ""
	r.pendingID = ""
	if c == nil {
		return nil
	}
	c.room = ""
	return []delivery{event(c, "peer_left", "", map[string]string{"reason": reason}), event(s.clients[r.host], "join_cancelled", "", map[string]string{"reason": reason})}
}
func (s *Server) closeRoom(r *room, typ, reason string) []delivery {
	delete(s.codes, r.code)
	delete(s.invites, r.invite)
	delete(s.rooms, r.id)
	var ds []delivery
	for _, id := range []string{r.host, r.guest, r.pending} {
		if c := s.clients[id]; c != nil {
			c.room = ""
			ds = append(ds, event(c, typ, "", map[string]string{"reason": reason}))
		}
	}
	for _, o := range r.ledger {
		if !o.accepted {
			continue
		}
		s.stats.Accepted++
		switch o.outcome {
		case "completed":
			s.stats.Completed++
		case "cancelled":
			s.stats.Cancelled++
		case "failed":
			s.stats.Failed++
		default:
			s.stats.Unknown++
		}
	}
	return ds
}
func (s *Server) report(r *room, c *client, m envelope) []delivery {
	var p struct {
		Kind     string `json:"event_kind"`
		Event    string `json:"event_id"`
		Transfer uint32 `json:"transfer_id"`
		Outcome  string `json:"outcome"`
		Duration string `json:"duration_bucket"`
		Size     string `json:"size_bucket"`
		Path     string `json:"path"`
	}
	bad := func() []delivery { return []delivery{failure(c, m.Request, "invalid_message")} }
	if decode(m.Payload, &p) != nil {
		return bad()
	}
	if p.Path != "" && p.Path != "direct" && p.Path != "relay" && p.Path != "unknown" {
		return bad()
	}
	if p.Duration != "" && p.Duration != "under_1s" && p.Duration != "1_10s" && p.Duration != "10_60s" && p.Duration != "over_60s" {
		return bad()
	}
	if p.Size != "" && p.Size != "zero" && p.Size != "under_1m" && p.Size != "1_10m" {
		return bad()
	}
	if p.Kind == "channel_open" {
		if p.Event != "" || p.Transfer != 0 || p.Outcome != "" {
			return bad()
		}
		if !r.channelOpen {
			r.channelOpen = true
			s.stats.ChannelOpen++
		}
		return nil
	}
	if !uuid.MatchString(p.Event) || p.Transfer == 0 {
		return bad()
	}
	if p.Kind != "file_accepted" && p.Kind != "file_terminal" {
		return bad()
	}
	if p.Kind == "file_accepted" && (c.id != r.guest || p.Outcome != "") {
		return bad()
	}
	if p.Kind == "file_terminal" && (p.Outcome != "completed" && p.Outcome != "cancelled" && p.Outcome != "failed") {
		return bad()
	}
	if p.Outcome == "completed" && c.id != r.guest {
		return bad()
	}
	if p.Outcome == "failed" && c.id != r.host {
		return bad()
	}
	o := r.ledger[p.Event]
	if o == nil {
		if len(r.ledger) >= 20 {
			return bad()
		}
		for _, v := range r.ledger {
			if v.transfer == p.Transfer {
				return bad()
			}
		}
		o = &observation{transfer: p.Transfer}
		r.ledger[p.Event] = o
	} else if o.transfer != p.Transfer {
		return bad()
	}
	if p.Kind == "file_accepted" {
		o.accepted = true
	} else if o.outcome != "completed" {
		o.outcome = p.Outcome
	}
	return nil
}

// Called under the room lock after approval or an authorized refresh.
func (s *Server) issueICE(r *room, c *client, now time.Time) map[string]any {
	r.issued[c.id]++
	r.issuedAt[c.id] = now
	servers := []map[string]any{}
	if len(s.config.STUNURLs) > 0 {
		servers = append(servers, map[string]any{"urls": s.config.STUNURLs})
	}
	expiry := now.Add(75 * time.Minute).Unix()
	if len(s.config.TURNURLs) > 0 {
		user := strconv.FormatInt(expiry, 10) + ":" + randomID()
		servers = append(servers, map[string]any{"urls": s.config.TURNURLs, "username": user, "credential": turnCredential(s.config.TURNSecret, user)})
	}
	return map[string]any{"ice_servers": servers, "expires_at": expiry, "relay_available": len(s.config.TURNURLs) > 0}
}
