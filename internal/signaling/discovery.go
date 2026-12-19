package signaling

import (
	"encoding/json"
	"net/netip"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const presenceTTL = 45 * time.Second

// This is an address-derived visibility hint, never proof of LAN membership or
// permission to join a room. Public IPv4 uses the exact NAT address; private
// IPv4 uses /24, IPv6 /64. No network addresses are disclosed to other clients.
func networkKey(value string) string {
	ip, e := netip.ParseAddr(value)
	if e != nil {
		return ""
	}
	ip = ip.Unmap()
	if ip.IsLoopback() {
		return "loopback"
	}
	if ip.Is4() {
		if ip.IsPrivate() {
			return netip.PrefixFrom(ip, 24).Masked().String()
		}
		return ip.String()
	}
	return netip.PrefixFrom(ip, 64).Masked().String()
}

type device struct {
	ID   string `json:"device_id"`
	Name string `json:"name"`
	Kind string `json:"kind"`
}
type deviceList struct {
	Self      device   `json:"self"`
	Devices   []device `json:"devices"`
	Truncated bool     `json:"truncated"`
	Visible   bool     `json:"visible"`
}

func deviceOf(c *client) device { return device{c.discoveryID, c.name, c.kind} }
func (s *Server) available(c *client, now time.Time) bool {
	return c.visible && c.network != "" && c.room == "" && c.ctx.Err() == nil && now.Sub(c.seen) < presenceTTL
}
func (s *Server) nearby(c *client, now time.Time) deviceList {
	list := deviceList{Self: deviceOf(c), Devices: []device{}, Visible: c.visible}
	if !s.available(c, now) {
		return list
	}
	for _, other := range s.clients {
		if c != other && c.network == other.network && s.available(other, now) {
			list.Devices = append(list.Devices, deviceOf(other))
		}
	}
	sort.Slice(list.Devices, func(i, j int) bool { return list.Devices[i].ID < list.Devices[j].ID })
	if len(list.Devices) > 24 {
		list.Truncated = true
		list.Devices = list.Devices[:24]
	}
	return list
}

// Called by the single sweep while holding the state mutex. Diffed, bounded
// lists avoid unbounded broadcasts or a goroutine per discovery request.
func (s *Server) discoveryUpdates(now time.Time) []delivery {
	var out []delivery
	for _, c := range s.clients {
		if c.name == "" {
			continue
		}
		list := s.nearby(c, now)
		raw, _ := json.Marshal(list)
		if string(raw) != c.discoveryLast {
			c.discoveryLast = string(raw)
			out = append(out, event(c, "device_list", "", list))
		}
	}
	return out
}
func validDeviceName(name string) bool {
	if !utf8.ValidString(name) || len(name) > 80 || utf8.RuneCountInString(name) > 32 || name == "" {
		return false
	}
	for _, r := range name {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != ' ' && r != '-' && r != '_' {
			return false
		}
	}
	return true
}
func (s *Server) discoveryMessage(c *client, m envelope, now time.Time) []delivery {
	fail := func(code string) []delivery { return []delivery{failure(c, m.Request, code)} }
	switch m.Type {
	case "set_presence":
		var p struct {
			Name    string `json:"name"`
			Kind    string `json:"kind"`
			Visible *bool  `json:"visible"`
		}
		if decode(m.Payload, &p) != nil || p.Visible == nil || (p.Kind != "phone" && p.Kind != "tablet" && p.Kind != "computer") {
			return fail("invalid_message")
		}
		name := strings.TrimSpace(p.Name)
		if name != "" && !validDeviceName(name) {
			return fail("invalid_message")
		}
		if c.discoveryID == "" {
			c.discoveryID = randomID()
		}
		if name == "" {
			name = strings.ToUpper(c.discoveryID[:4]) + " " + p.Kind
		}
		c.name = name
		c.kind = p.Kind
		c.visible = *p.Visible
		c.seen = now
		return []delivery{event(c, "device_list", m.Request, s.nearby(c, now))}
	case "discover_devices":
		if !empty(m.Payload) || c.name == "" {
			return fail("invalid_message")
		}
		c.seen = now
		return []delivery{event(c, "device_list", m.Request, s.nearby(c, now))}
	case "connect_device":
		var p struct {
			Device string `json:"device_id"`
		}
		if decode(m.Payload, &p) != nil || len(p.Device) != 32 {
			return fail("invalid_message")
		}
		if !s.available(c, now) {
			return fail("invalid_state")
		}
		var target *client
		for _, other := range s.clients {
			if other != c && other.discoveryID == p.Device && other.network == c.network && s.available(other, now) {
				target = other
				break
			}
		}
		if target == nil {
			return fail("room_unavailable")
		}
		limit := s.ips[c.ip]
		if !limit.create.take(now, 3.0/60, 3) {
			return fail("rate_limited")
		}
		if len(s.rooms) >= s.config.MaxRooms {
			return fail("capacity_reached")
		}
		r := &room{id: randomID(), host: c.id, pending: target.id, pendingID: randomID(), created: now, active: now, pendingUntil: now.Add(s.config.PendingTTL), discovered: true, candidates: map[string]int{}, issued: map[string]int{}, issuedAt: map[string]time.Time{}, activityAt: map[string]time.Time{}, ledger: map[string]*observation{}}
		s.rooms[r.id] = r
		c.room = r.id
		target.room = r.id
		s.stats.PairingAttempts++
		return []delivery{event(c, "connection_requested", m.Request, map[string]string{"device_name": target.name}), event(target, "connection_request", "", map[string]string{"pending_id": r.pendingID, "device_name": c.name})}
	case "accept_device", "reject_device":
		var p struct {
			Pending string `json:"pending_id"`
		}
		if decode(m.Payload, &p) != nil || p.Pending == "" {
			return fail("invalid_message")
		}
		r := s.rooms[c.room]
		if r == nil || !r.discovered || r.pending != c.id || r.pendingID != p.Pending {
			return fail("not_authorized")
		}
		if !now.Before(r.pendingUntil) {
			return s.closeRoom(r, "peer_left", "confirmation_timeout")
		}
		if m.Type == "reject_device" {
			return s.closeRoom(r, "peer_left", "rejected")
		}
		return s.pairRoom(r, c, m.Request, now)
	}
	return fail("invalid_message")
}
func (s *Server) pairRoom(r *room, requester *client, req string, now time.Time) []delivery {
	r.guest = r.pending
	r.pending = ""
	r.pendingID = ""
	delete(s.codes, r.code)
	delete(s.invites, r.invite)
	r.code = ""
	r.invite = ""
	r.active = now
	r.phrase = confirmationPhrase()
	s.stats.Paired++
	var out []delivery
	for _, entry := range []struct{ id, role string }{{r.host, "host"}, {r.guest, "guest"}} {
		target := s.clients[entry.id]
		other := s.other(r, target)
		request := ""
		if target == requester {
			request = req
		}
		name := "Device"
		if other != nil && other.name != "" {
			name = other.name
		}
		data := map[string]any{"room_id": r.id, "role": entry.role, "phrase": r.phrase, "peer_name": name}
		if target.inlineICE {
			data["ice_config"] = s.issueICE(r, target, now)
		}
		out = append(out, event(target, "paired", request, data))
	}
	return out
}
