package ws

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// seat_use.go: which of a seat's devices passes for it by itself
// (#9317, ADR 0009's amendment of 2026-12-27).
//
// A seat can be open in several tabs or devices, and each browser decides
// its own automatic passes from pins, a hold and an undo only it knows.
// So one of them is in use, the one a person used last, and only that one
// passes. The browser names itself and says how long ago it was used on
// its `visibility` frames; the hub picks, and tells a device whenever the
// answer changes. A device is in use until told otherwise, so a seat open
// once is sent nothing.
//
// A connection that names no tab (an older client, an MCP seat, a test)
// takes no part, and passes as it always did.
//
// All of it is in memory and none of it reaches another seat.

const (
	// seatTakeover is how long the device in use may be closed, hidden
	// behind a visible one, or silent before another takes over. Long
	// enough for a reload and the first rungs of the client's reconnect
	// ladder.
	seatTakeover = 10 * time.Second
	// seatUseTick is how often a seat open more than once is looked at.
	seatUseTick = 2 * time.Second
	// maxTabLen bounds the tab name a client may send (it sends a UUID).
	maxTabLen = 64
)

// seatUseKey is one person at one seat. An admin who opens a player's
// seat is somebody else, and takes no pass away from the player.
type seatUseKey struct {
	seatKey
	user       uuid.UUID
	adminToken bool
}

// seatDevice is one tab or device of a seat. Guarded by Hub.mu.
type seatDevice struct {
	c      *Client // nil once its connection has closed
	usedAt time.Time
	// joined breaks a tie: with neither used, the one open longest.
	joined   time.Time
	hiddenAt time.Time // zero while visible
	goneAt   time.Time // zero while connected
	// probedAt is when the oldest unanswered ping went out. A phone that
	// slept or lost its network keeps its socket open here for a minute.
	probedAt time.Time
}

// seatUse is a seat's devices, by tab name.
type seatUse struct {
	devices map[string]*seatDevice
	inUse   string
	ticking bool
}

func (c *Client) seatUseKey() seatUseKey {
	return seatUseKey{
		seatKey:    seatKey{c.gameID, c.playerID},
		user:       c.userID,
		adminToken: c.admin && c.userID == uuid.Nil,
	}
}

// noteSeatUse records what a visibility frame says about the device
// behind c, and picks again.
func (h *Hub) noteSeatUse(c *Client, in protocol.VisibilityPayload) {
	if in.Tab == "" || c.playerID == uuid.Nil || c.readOnly {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if c.gone {
		return
	}
	now := h.now()
	key := c.seatUseKey()
	u := h.seatUses[key]
	if u == nil {
		u = &seatUse{devices: make(map[string]*seatDevice)}
		if h.seatUses == nil {
			h.seatUses = make(map[seatUseKey]*seatUse)
		}
		h.seatUses[key] = u
	}
	d := u.devices[in.Tab]
	if c.seatTab != "" && (d == nil || d.c != c) {
		// One page per connection, and one whose page has dialled again
		// no longer speaks for it.
		return
	}
	if d == nil {
		d = &seatDevice{joined: now}
		// A page opened just after the device in use closed is that
		// device reloaded, or the person moving to another: it stands
		// in its place, with no wait.
		if last := u.devices[u.inUse]; last != nil && last.c == nil {
			d.usedAt = last.usedAt
			delete(u.devices, u.inUse)
			u.inUse = in.Tab
		}
		u.devices[in.Tab] = d
	}
	if d.c != c {
		// A new page, or a new connection of the same one.
		d.c, d.goneAt, d.probedAt = c, time.Time{}, time.Time{}
		c.seatTab = in.Tab
	}
	switch {
	case *in.Visible:
		d.hiddenAt = time.Time{}
	case d.hiddenAt.IsZero():
		d.hiddenAt = now
	}
	if in.IdleMS != nil {
		// The client counts from the use, not from a clock the two
		// machines would have to share.
		idle := time.Duration(min(max(*in.IdleMS, 0), int64(24*time.Hour/time.Millisecond))) * time.Millisecond
		if at := now.Add(-idle); at.After(d.usedAt) {
			d.usedAt = at
		}
	}
	h.pickSeatUseLocked(key, u, now)
}

// leaveSeatUseLocked marks c's device closed. It keeps its place for
// seatTakeover, so a reload or a dropped socket hands nothing over.
// Caller holds h.mu for writing.
func (h *Hub) leaveSeatUseLocked(c *Client) {
	if c.seatTab == "" {
		return
	}
	key := c.seatUseKey()
	u := h.seatUses[key]
	if u == nil {
		return
	}
	d := u.devices[c.seatTab]
	if d == nil || d.c != c {
		return
	}
	now := h.now()
	d.c, d.goneAt = nil, now
	h.pickSeatUseLocked(key, u, now)
}

// unanswered reports whether d has said nothing since it was last pinged.
func (d *seatDevice) unanswered() bool {
	return d.c != nil && !d.probedAt.IsZero() && d.c.heardAt.Load() < d.probedAt.UnixNano()
}

// rank orders devices before their last use: 2 is one that can pass now,
// 1 one hidden for a while (a hidden phone's timers sleep), 0 one that
// has stopped answering.
func (d *seatDevice) rank(now time.Time, takeover time.Duration) int {
	switch {
	case d.unanswered() && now.Sub(d.probedAt) >= takeover:
		return 0
	case !d.hiddenAt.IsZero() && now.Sub(d.hiddenAt) >= takeover:
		return 1
	}
	return 2
}

// pickSeatUseLocked chooses the device in use, tells each device whose
// answer changed, and keeps the seat's tick going while there is more
// than one device or one that has gone. Caller holds h.mu for writing.
func (h *Hub) pickSeatUseLocked(key seatUseKey, u *seatUse, now time.Time) {
	takeover := h.seatTakeoverAfter()
	for tab, d := range u.devices {
		if d.c == nil && now.Sub(d.goneAt) >= takeover {
			delete(u.devices, tab)
		}
	}
	if len(u.devices) == 0 {
		delete(h.seatUses, key)
		return
	}
	best := ""
	for tab, d := range u.devices {
		if best == "" || d.before(u.devices[best], tab == u.inUse, best == u.inUse, now, takeover) {
			best = tab
		}
	}
	u.inUse = best
	wait := len(u.devices) > 1
	for tab, d := range u.devices {
		if d.c == nil {
			wait = true
			continue
		}
		d.c.tellSeatUseLocked(tab == best)
	}
	if wait && !u.ticking && !h.closed {
		u.ticking = true
		tick := seatUseTick
		if h.seatUseTick > 0 {
			tick = h.seatUseTick
		}
		time.AfterFunc(tick, func() { h.tickSeatUse(key, u) })
	}
}

// before reports whether d is in use rather than o.
func (d *seatDevice) before(o *seatDevice, dInUse, oInUse bool, now time.Time, takeover time.Duration) bool {
	if a, b := d.rank(now, takeover), o.rank(now, takeover); a != b {
		return a > b
	}
	if !d.usedAt.Equal(o.usedAt) {
		return d.usedAt.After(o.usedAt)
	}
	if dInUse != oInUse {
		return dInUse
	}
	return d.joined.Before(o.joined)
}

// tickSeatUse pings a seat's devices and picks again: what has been
// closed, hidden or silent for long enough shows only with time.
func (h *Hub) tickSeatUse(key seatUseKey, u *seatUse) {
	h.mu.Lock()
	u.ticking = false
	if h.closed || h.seatUses[key] != u {
		h.mu.Unlock()
		return
	}
	now := h.now()
	var ping []*Client
	for _, d := range u.devices {
		if d.c == nil || d.unanswered() {
			continue
		}
		d.probedAt = now
		ping = append(ping, d.c)
	}
	h.pickSeatUseLocked(key, u, now)
	h.mu.Unlock()
	for _, c := range ping {
		// The browser answers this itself, a hidden tab too. A failed
		// write is the write pump's to notice.
		_ = c.conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(writeWait))
	}
}

func (h *Hub) seatTakeoverAfter() time.Duration {
	if h.seatTakeover > 0 {
		return h.seatTakeover
	}
	return seatTakeover
}

// tellSeatUseLocked tells c whether it is the device in use, when that is
// news to it. Caller holds h.mu for writing, and c is in h.clients.
func (c *Client) tellSeatUseLocked(here bool) {
	if c.usedElsewhere == !here {
		return
	}
	c.usedElsewhere = !here
	payload, err := json.Marshal(protocol.SeatUsePayload{Here: here})
	if err != nil {
		c.log.Error("ws marshal seat use", "err", err)
		return
	}
	raw, err := json.Marshal(protocol.Frame{V: protocol.Version, Kind: protocol.KindSeatUse, Payload: payload})
	if err != nil {
		c.log.Error("ws marshal seat use frame", "err", err)
		return
	}
	c.sendOut(protocol.KindSeatUse, outFrame{raw: raw})
}

// passesElsewhere reports whether another device passes for c's seat.
func (h *Hub) passesElsewhere(c *Client) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return c.usedElsewhere
}
