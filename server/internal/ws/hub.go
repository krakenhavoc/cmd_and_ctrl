// Package ws wraps gorilla/websocket with a small hub-and-client pattern
// following the canonical gorilla chat example. As of S04 the hub speaks
// to multiple concurrent games via a RoomManager: every client is bound
// to one game (game UUID in the `?game=` query param) and one optional
// seat (player UUID in `?player=`). Action frames mutate only the bound
// game; broadcasts are scoped to clients sharing that game, each with a
// per-viewer filtered snapshot.
package ws

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/actions"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/capacity"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/contain"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/metrics"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/moderation"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/util/clientip"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/util/ratelimit"
)

// Timing constants mirror the canonical gorilla/websocket chat example
// (examples/chat/client.go). Documented inline so future readers don't
// need to find the source.
const (
	writeWait      = 10 * time.Second    // max time to wait for a single outbound write
	pongWait       = 60 * time.Second    // max time to wait for a pong response from a peer
	pingPeriod     = (pongWait * 9) / 10 // ping period must be less than pongWait
	maxMessageSize = 64 * 1024           // max inbound frame size — will grow once game state frames exist
)

// baseUpgrader carries the tunable buffer sizes. The CheckOrigin hook
// is installed per-Hub in NewHub so each hub can honour its own
// allowed-origins configuration without a package-level global.
var baseUpgrader = websocket.Upgrader{
	ReadBufferSize:  4096,
	WriteBufferSize: 4096,
}

// Hub is the central registry of connected WebSocket clients. It is safe
// for concurrent use.
type Hub struct {
	mu      sync.RWMutex
	clients map[*Client]struct{}
	closed  bool // set by Shutdown; blocks new registrations
	log     *slog.Logger
	wg      sync.WaitGroup // tracks active read/write pumps for graceful shutdown

	// manager holds the set of active Rooms keyed by game ID. A nil
	// manager means the hub accepts only ping/pong and rejects every
	// action frame or multi-game upgrade with an internal error.
	//
	// Stored in an atomic.Pointer so SetManager and the read-side
	// accesses in ServeWS/handleAction don't race. The production
	// call pattern (SetManager on startup) is also serialised by
	// construction, but the atomic makes the ordering explicit.
	manager atomic.Pointer[RoomManager]

	// authorize is an optional hook that runs per WebSocket upgrade
	// request AFTER the request has been admitted at the HTTP layer
	// (status-200 handshake) but BEFORE the connection is registered.
	// It is responsible for extracting the caller's identity (token
	// validation, principal lookup) and enforcing that the caller is
	// allowed to bind to the requested ?game=/?player= pair. A non-nil
	// error rejects the upgrade with an HTTP error; a nil error
	// proceeds with the returned gameID and playerID as the client's
	// bound identity — which may differ from the raw query values
	// (e.g. the authorizer could resolve a session token to a player
	// ID and ignore the query param altogether).
	//
	// If authorize is nil, the hub falls back to reading ?game= and
	// ?player= directly from the query string with no validation —
	// this is the legacy S01–S03 path that pre-lobby tests still use.
	authorize UpgradeAuthorizer

	// upgrader carries this hub's CheckOrigin. Built once in NewHub
	// so hot-path upgrades don't allocate, and so the allowed-origin
	// set can be tweaked via SetAllowedOrigins without touching the
	// package-level state.
	upgrader websocket.Upgrader

	// deflate offers permessage-deflate (deflate.go). Set by
	// SetDeflate before the hub serves.
	deflate bool

	// allowedOrigins is a case-insensitive set of hostnames that
	// CheckOrigin will honour in addition to same-origin. Empty by
	// default (same-origin only). Protected by originsMu.
	originsMu      sync.RWMutex
	allowedOrigins map[string]struct{}

	// clock is what the frame limits read the time from
	// (ADR 0122 §6.1). Nil is time.Now; a test sets it before serving.
	clock func() time.Time

	// actionLimit and chatLimit bound each seat's actions and chat
	// (frame_limits.go).
	actionLimit *ratelimit.Limiter
	chatLimit   *ratelimit.Limiter

	// maxConns is the live-connection ceiling (ADR 0148, #2977). 0 is
	// no cap. Read on every upgrade, so it is an atomic.
	maxConns atomic.Int64

	// seatLeft is when each seat last stopped being present: a seat
	// connection closed, or reported its tab hidden (ADR 0162 §2,
	// presence.go). Guarded by mu.
	seatLeft map[seatKey]time.Time
	// seatOffline is when each seat's last bound connection closed,
	// and seatSeen when the hub first saw a seat away that it has no
	// departure for (ADR 0177 §1, presence.go). Guarded by mu.
	seatOffline map[seatKey]time.Time
	seatSeen    map[seatKey]time.Time

	// seatUses is which device passes for each seat (#9317,
	// seat_use.go). Guarded by mu. seatTakeover and seatUseTick replace
	// the constants of those names when a test sets them before serving.
	seatUses     map[seatUseKey]*seatUse
	seatTakeover time.Duration
	seatUseTick  time.Duration
}

// Binding is what the upgrade authorizer hands to the hub: the
// (gameID, playerID) pair the connection should bind to, plus a
// `ReadOnly` flag that gates mutation frames at the hub layer.
//
// ReadOnly = true marks the connection as a spectator (S11) — it
// receives snapshot broadcasts but any incoming `action` frame is
// rejected with bad_request. Admin spectators (admin session, no
// `?player=`) keep ReadOnly = false because admins legitimately
// need to mutate state on a player's behalf.
//
// UserID and IssuedAt identify the session behind the connection, for
// EvictUserSessions (ADR 0051 decision 6). The hub does not interpret
// them otherwise. UserID is uuid.Nil for admin, spectator and guest
// sessions, which can never be evicted that way.
type Binding struct {
	GameID   uuid.UUID
	PlayerID uuid.UUID
	ReadOnly bool
	UserID   uuid.UUID
	IssuedAt time.Time
	// SpectatorID, SpectatorName and DiscordID describe the spectator
	// session behind a read-only connection (#3113), so the table can
	// list who is watching and the lobby can report, remove or block
	// one. Zero / empty for everything that is not a spectator session.
	// SpectatorName is the label the spectator gave or signed in with;
	// DiscordID is their Discord snowflake when signed in, used to block
	// them and never sent to a client.
	SpectatorID   uuid.UUID
	SpectatorName string
	DiscordID     string
	// Admin marks a connection authenticated as an admin: the shared
	// token, or a signed-in person on the admin allowlist (ADR 0110 §3,
	// lobby.WSAuthorizer decides). An admin may bind to a player's
	// seat — their own included — so PlayerID alone cannot tell an
	// admin from that player; the table host gates (ADR 0075,
	// Room.CanManageTable) and the card overrides
	// (actions.Action.Admin) need the difference.
	Admin bool
}

// UpgradeAuthorizer validates an incoming WebSocket upgrade and
// returns the binding the connection should carry. A nil error means
// the upgrade is allowed; any non-nil error is converted to an HTTP
// 401/403 response before the upgrade completes.
//
// The authorizer owns session-token validation, seat-ownership checks,
// and any other policy decisions. It is the *only* place the hub
// looks for identity — the hub itself has no notion of auth.
type UpgradeAuthorizer interface {
	AuthorizeUpgrade(r *http.Request) (Binding, error)
}

// UpgradeAuthorizerFunc is a function adapter for UpgradeAuthorizer,
// handy for tests and for wiring in a one-off closure from main.go
// without declaring a named type.
type UpgradeAuthorizerFunc func(r *http.Request) (Binding, error)

// AuthorizeUpgrade implements UpgradeAuthorizer by calling f.
func (f UpgradeAuthorizerFunc) AuthorizeUpgrade(r *http.Request) (Binding, error) {
	return f(r)
}

// NewHub creates an empty hub with no manager and no authorizer attached.
func NewHub(log *slog.Logger) *Hub {
	if log == nil {
		log = slog.Default()
	}
	h := &Hub{
		clients:        make(map[*Client]struct{}),
		log:            log,
		allowedOrigins: make(map[string]struct{}),
	}
	h.actionLimit = newActionLimiter(h.now)
	h.chatLimit = newChatLimiter(h.now)
	h.upgrader = baseUpgrader
	h.upgrader.CheckOrigin = h.checkOrigin
	return h
}

// SetAllowedOrigins replaces the set of cross-origin hostnames the hub
// will accept WebSocket upgrades from. Same-origin requests (Origin
// host == Host) and requests with no Origin header (CLI, tests) are
// always allowed. Hostnames are matched case-insensitively; include
// the port (e.g. "192.168.1.20:8080") if it differs from the default.
func (h *Hub) SetAllowedOrigins(origins []string) {
	set := make(map[string]struct{}, len(origins))
	for _, o := range origins {
		o = strings.TrimSpace(o)
		if o == "" {
			continue
		}
		// Accept a full URL ("https://lan.local") or a bare host.
		if u, err := url.Parse(o); err == nil && u.Host != "" {
			set[strings.ToLower(u.Host)] = struct{}{}
			continue
		}
		set[strings.ToLower(o)] = struct{}{}
	}
	h.originsMu.Lock()
	h.allowedOrigins = set
	h.originsMu.Unlock()
}

// checkOrigin is the hub's CheckOrigin hook. Same-origin is always
// allowed; cross-origin requires the Origin host to be in the
// configured allow-set. An empty Origin (non-browser clients) is
// treated as same-origin — the browser hijacking threat model only
// applies when a browser is the caller.
func (h *Hub) checkOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" {
		h.log.Warn("ws upgrade rejected: bad Origin", "origin", origin)
		return false
	}
	if strings.EqualFold(u.Host, r.Host) {
		return true
	}
	h.originsMu.RLock()
	_, ok := h.allowedOrigins[strings.ToLower(u.Host)]
	h.originsMu.RUnlock()
	if !ok {
		h.log.Warn("ws upgrade rejected by CheckOrigin", "origin", origin, "host", r.Host)
	}
	return ok
}

// SetManager attaches a RoomManager to the hub. The atomic pointer
// makes this race-free against concurrent reads; the production call
// pattern (SetManager on startup, before the HTTP server starts) also
// serialises it by construction.
func (h *Hub) SetManager(m *RoomManager) {
	h.manager.Store(m)
}

// SetAuthorizer installs a per-upgrade authorization hook. Passing nil
// restores the legacy no-auth path that reads ?game= and ?player=
// from the query string directly. See UpgradeAuthorizer.
func (h *Hub) SetAuthorizer(a UpgradeAuthorizer) {
	h.authorize = a
}

// SetRoom is a backward-compat convenience: it wraps the given room in
// a single-game RoomManager and installs it via SetManager. Tests and
// the single-game dev server (behind CMDCTRL_SEED_DEMO) still call
// this; the multi-game code path uses SetManager directly.
func (h *Hub) SetRoom(r *Room) {
	mgr := NewRoomManager(h.log, "")
	mgr.Register(r)
	h.SetManager(mgr)
}

// loadManager returns the currently attached manager, or nil if none.
func (h *Hub) loadManager() *RoomManager {
	return h.manager.Load()
}

// resolveRoom looks up the room for a connected client. Returns nil
// if the manager has been removed or the client's game ID no longer
// resolves to a live room (e.g. the lobby evicted it mid-session).
func (h *Hub) resolveRoom(c *Client) *Room {
	mgr := h.loadManager()
	if mgr == nil {
		return nil
	}
	return mgr.Get(c.gameID)
}

// admit atomically adds a client to the hub AND increments the pump
// WaitGroup by 2, under a single hold of h.mu. Returns false if the
// hub has been shut down, in which case the caller must close the
// connection and bail without spawning pumps.
//
// The combined register + wg.Add invariant is load-bearing: if wg.Add
// ran outside the lock, Shutdown could observe a client in h.clients,
// call wg.Wait() (which returns immediately if no pump has Added yet
// for this client), and then the caller's subsequent wg.Add would be
// "Add after Wait with counter 0" — documented sync.WaitGroup misuse
// that panics at runtime.
func (h *Hub) admit(c *Client) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return false
	}
	// Stamped here, under the write lock that makes the client
	// visible, so LiveSockets (read lock) never sees it unset.
	c.connectedAt = h.now()
	h.clients[c] = struct{}{}
	h.wg.Add(2)
	return true
}

func (h *Hub) unregister(c *Client) {
	h.mu.Lock()
	_, ok := h.clients[c]
	if ok {
		delete(h.clients, c)
		close(c.send)
		c.gone = true
		if c.feed == nil {
			if !c.hidden {
				h.markLeftLocked(c)
			}
			h.markOfflineLocked(c)
			h.leaveSeatUseLocked(c)
		}
	}
	h.mu.Unlock()
	// Outside the hub's lock: the feed takes its own, and sends under
	// it take the hub's read lock (sendFeed).
	if ok && c.feedDetach != nil {
		c.feedDetach()
	}
}

// MetricsSockets lists every live connection for the metrics tables
// collector (ADR 0123 §3): its game, its seat (zero for none) and its
// role. It copies under the hub's read lock and takes no other lock,
// so a scrape never holds the hub and a room or the lobby at once.
func (h *Hub) MetricsSockets() []metrics.Socket {
	h.mu.RLock()
	defer h.mu.RUnlock()
	out := make([]metrics.Socket, 0, len(h.clients))
	for c := range h.clients {
		if c.feed != nil {
			// A feed socket (the draft) is at no table.
			continue
		}
		out = append(out, metrics.Socket{
			Game:   metrics.Key(c.gameID),
			Player: metrics.Key(c.playerID),
			Role:   c.role(),
		})
	}
	return out
}

// LiveSocket is one live connection as the admin views read it (ADR
// 0124 §5): MetricsSockets' sibling, with the session's user and the
// connection time. It carries a user ID, so it never reaches the
// metrics package (ADR 0123's rule); Metrics strips it to the
// metrics type.
type LiveSocket struct {
	GameID   uuid.UUID
	PlayerID uuid.UUID // uuid.Nil for a connection with no seat
	// UserID is the signed-in person behind the session, uuid.Nil for
	// a guest, a guest spectator or the shared admin token.
	UserID   uuid.UUID
	ReadOnly bool
	Admin    bool
	// ConnectedAt is when the hub admitted the connection.
	ConnectedAt time.Time
	// Hidden is the connection's latest visibility frame (ADR 0162
	// §2): true once it said its tab is hidden. A connection that never
	// sent one is visible.
	Hidden bool
}

// Role is the connection's role label (metrics.WSRole): seat,
// spectator or admin, exactly as MetricsSockets reports it.
func (s LiveSocket) Role() string {
	return metrics.WSRole(s.PlayerID != uuid.Nil, s.ReadOnly)
}

// Metrics is the socket as MetricsSockets would have copied it: game,
// seat and role, no user and no time.
func (s LiveSocket) Metrics() metrics.Socket {
	return metrics.Socket{Game: metrics.Key(s.GameID), Player: metrics.Key(s.PlayerID), Role: s.Role()}
}

// LiveSockets lists every live connection for the admin views' Live
// now (ADR 0124 §5). Like MetricsSockets it copies under the hub's
// read lock and takes no other lock, so a caller never holds the hub
// and a room or the lobby at once.
func (h *Hub) LiveSockets() []LiveSocket {
	h.mu.RLock()
	defer h.mu.RUnlock()
	out := make([]LiveSocket, 0, len(h.clients))
	for c := range h.clients {
		if c.feed != nil {
			// Live now lists who is at which table; a draft socket is
			// at none.
			continue
		}
		out = append(out, LiveSocket{
			GameID:      c.gameID,
			PlayerID:    c.playerID,
			UserID:      c.userID,
			ReadOnly:    c.readOnly,
			Admin:       c.admin,
			ConnectedAt: c.connectedAt,
			Hidden:      c.hidden,
		})
	}
	return out
}

// ConnectedSeats is the set of seats at gameID that hold a live, non-
// spectator socket: who is still on the table's page. The lobby's rematch
// watcher reads it to tell when every human has left the results screen
// (#3285). Like LiveSockets it copies under the hub's read lock and takes
// no other lock.
func (h *Hub) ConnectedSeats(gameID uuid.UUID) map[uuid.UUID]bool {
	out := map[uuid.UUID]bool{}
	if gameID == uuid.Nil {
		return out
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.clients {
		if c.gameID == gameID && c.playerID != uuid.Nil && !c.readOnly {
			out[c.playerID] = true
		}
	}
	return out
}

// rejectReasonFor maps the status an authorizer refused an upgrade
// with onto cmdctrl_ws_upgrade_rejections_total's reason.
func rejectReasonFor(status int) string {
	switch status {
	case http.StatusBadRequest:
		return metrics.RejectBadRequest
	case http.StatusUnauthorized:
		return metrics.RejectUnauthorized
	case http.StatusForbidden:
		return metrics.RejectForbidden
	}
	return metrics.RejectRejected
}

// SetMaxConnections installs the live-connection ceiling. 0 (the
// default) is no cap. The ceiling gates sockets from someone with no
// seat; a seated player and an admin always connect. It is a soft cap:
// the check and the admit are not one atomic step, so a burst of
// simultaneous newcomers can overshoot it by the burst.
func (h *Hub) SetMaxConnections(n int) { h.maxConns.Store(int64(n)) }

// connectionsFull reports whether the live count has reached the cap.
func (h *Hub) connectionsFull() bool {
	max := h.maxConns.Load()
	return max > 0 && int64(h.Count()) >= max
}

// refuseFull turns a newcomer away at the connection cap. A browser
// cannot read the body of a refused handshake, so the upgrade is
// ACCEPTED, one error frame carrying capacity.CodeServerFull is
// written, and the socket closes with 1013 (try again later). The
// client shows the frame's message and retries on its own ladder.
func (h *Hub) refuseFull(w http.ResponseWriter, r *http.Request) {
	metrics.WSUpgradeRejected(metrics.RejectCapacity)
	metrics.CapacityRefused(metrics.RefuseWSConnections)
	conn, err := h.upgrade(w, r)
	if err != nil {
		h.log.Warn("ws upgrade failed while refusing at the connection cap", "err", err, "remote", clientip.FromRequest(r))
		return
	}
	defer func() { _ = conn.Close() }()
	body, _ := json.Marshal(protocol.ErrorPayload{Code: capacity.CodeServerFull, Message: capacity.Message})
	frame, err := json.Marshal(protocol.Frame{V: protocol.Version, Kind: protocol.KindError, Payload: body})
	if err == nil {
		_ = conn.SetWriteDeadline(time.Now().Add(writeWait))
		_ = conn.WriteMessage(websocket.TextMessage, frame)
	}
	_ = conn.WriteControl(
		websocket.CloseMessage,
		websocket.FormatCloseMessage(websocket.CloseTryAgainLater, capacity.Message),
		time.Now().Add(writeWait),
	)
}

// Count returns the current number of connected clients.
func (h *Hub) Count() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}

// ServeWS upgrades the HTTP connection to a WebSocket and registers a
// new client. Intended to be mounted at /ws on the HTTP mux. Returns
// 503 if the hub has already been shut down, 400 if the requested
// game does not resolve, and 401/403 if an authorizer is attached and
// rejects the request.
//
// Query params (when no authorizer is attached):
//
//	?game=<uuid>   — target game ID. Optional if the manager holds
//	                 exactly one room (tests and single-game dev).
//	?player=<uuid> — viewer identity, for per-client visibility
//	                 filtering. Optional: omitting it yields a
//	                 spectator view where every opponent hand is
//	                 hidden.
func (h *Hub) ServeWS(w http.ResponseWriter, r *http.Request) {
	// Fast path: refuse new connections once shutdown has begun.
	h.mu.RLock()
	closed := h.closed
	h.mu.RUnlock()
	if closed {
		metrics.WSUpgradeRejected(metrics.RejectShuttingDown)
		http.Error(w, "server shutting down", http.StatusServiceUnavailable)
		return
	}

	binding, err := h.resolveBinding(r)
	if err != nil {
		// resolveBinding logs nothing — we log here so that auth
		// failures are visible at exactly one level.
		h.log.Warn("ws upgrade rejected", "err", err, "remote", clientip.FromRequest(r))
		status := statusFor(err)
		metrics.WSUpgradeRejected(rejectReasonFor(status))
		http.Error(w, err.Error(), status)
		return
	}
	gameID, playerID := binding.GameID, binding.PlayerID

	// If the client requested a specific game, confirm that game
	// resolves before burning a socket on it. A gameID of uuid.Nil
	// means "no game bound" (ping-only connection) — allowed even
	// without a manager so pre-S04 seams (the healthcheck/ping
	// tests) continue to work unchanged.
	var room *Room
	if gameID != uuid.Nil {
		mgr := h.loadManager()
		if mgr == nil {
			metrics.WSUpgradeRejected(metrics.RejectNoManager)
			http.Error(w, "server has no room manager", http.StatusServiceUnavailable)
			return
		}
		room = mgr.Get(gameID)
		if room == nil {
			metrics.WSUpgradeRejected(metrics.RejectGameNotFound)
			http.Error(w, "game not found", http.StatusNotFound)
			return
		}
		// If a player ID was supplied, validate it is actually a seat
		// in the requested game. A mismatch is almost certainly a
		// client bug; reject the upgrade rather than let the client
		// bind to a non-existent viewer and silently receive
		// spectator views.
		if playerID != uuid.Nil && room.Game.PlayerByID(playerID) == nil {
			metrics.WSUpgradeRejected(metrics.RejectPlayerNotInGame)
			http.Error(w, "player not in game", http.StatusForbidden)
			return
		}
	}

	// The connection cap (ADR 0148). Checked before the snapshot is
	// built, which is the expensive part of an admit, so a flood of
	// refused sockets costs a handshake and a frame each. A seated
	// player and an admin are never asked: the first is mid-game or
	// reconnecting to a table that is already counted, the second is
	// the operator looking at a full server.
	if binding.PlayerID == uuid.Nil && !binding.Admin && h.connectionsFull() {
		h.refuseFull(w, r)
		return
	}

	conn, err := h.upgrade(w, r)
	if err != nil {
		metrics.WSUpgradeRejected(metrics.RejectUpgradeFailed)
		h.log.Error("ws upgrade failed", "err", err, "remote", clientip.FromRequest(r))
		return
	}
	client := &Client{
		hub:      h,
		conn:     conn,
		send:     make(chan outFrame, 16),
		log:      h.log.With("remote", clientip.FromRequest(r), "game", gameID.String(), "player", playerID.String()),
		gameID:   gameID,
		playerID: playerID,
		readOnly: binding.ReadOnly,
		admin:    binding.Admin,
		userID:   binding.UserID,
		issuedAt: binding.IssuedAt,

		spectatorID:   binding.SpectatorID,
		spectatorName: binding.SpectatorName,
		discordID:     binding.DiscordID,
	}

	// Pre-stage the initial snapshot into the client's send channel
	// BEFORE the client becomes visible to broadcastToRoom. This closes
	// the "initial snapshot arrives after a concurrent action's
	// broadcast" race: since the client is not yet in h.clients, no
	// concurrent Apply can broadcast to this channel, so the initial
	// snapshot is guaranteed to be the first frame the new client
	// sees. The channel is freshly-created and buffered at 16, so the
	// non-blocking send inside sendRaw always succeeds here.
	//
	// The pre-staged seq is remembered so the post-admit re-check
	// below can detect a broadcast that landed in the gap between
	// this Snapshot and admit — such a broadcast misses the client
	// (not yet in h.clients) and would otherwise leave it rendering
	// stale state until the next action.
	// stageSnapshot captures the room's current state, filters it for
	// this viewer, and queues it on the client's send channel. Shared
	// by the pre-admit stage and the post-admit catch-up below so the
	// filter/marshal/log sequence lives in one place.
	stageSnapshot := func(label string) (uint64, bool) {
		view, seq, err := room.Snapshot()
		if err != nil {
			client.log.Error("build "+label+" snapshot failed", "err", err)
			return 0, false
		}
		// The connection is not admitted yet, so its own seat would
		// read as offline in the very frame that says it is back.
		view = h.stampPresenceExcept(room, view, playerID, binding.ReadOnly)
		raw, marshalErr := marshalSnapshotPayload(protocol.SnapshotPayload{
			Seq:         seq,
			Generation:  room.Generation(),
			RestoredSeq: room.RestoredSeq(),
			Game:        protocol.FilterViewFor(view, viewerIDForFilter(playerID, binding.Admin)),
		})
		if marshalErr != nil {
			client.log.Error("marshal "+label+" snapshot failed", "err", marshalErr)
			return 0, false
		}
		client.sendRaw(protocol.KindSnapshot, raw)
		room.noteFirstFrame()
		client.log.Debug("staged "+label+" snapshot", "seq", seq)
		return seq, true
	}
	var preStagedSeq uint64
	preStaged := false
	if room != nil {
		preStagedSeq, preStaged = stageSnapshot("initial")
	}

	// admit() atomically registers the client AND increments the wg
	// by 2 under a single hold of h.mu. That combined critical section
	// prevents Shutdown from observing a client whose wg.Add hasn't
	// run yet, which would be "Add after Wait with counter 0" — a
	// runtime panic.
	if !h.admit(client) {
		// A Shutdown raced us between the fast-path check and admit.
		// Close the freshly-upgraded socket and bail. No pumps have
		// been spawned, so no wg.Done is owed.
		metrics.WSUpgradeRejected(metrics.RejectShuttingDown)
		_ = conn.WriteControl(
			websocket.CloseMessage,
			websocket.FormatCloseMessage(websocket.CloseGoingAway, "server shutting down"),
			time.Now().Add(writeWait),
		)
		_ = conn.Close()
		return
	}

	// Post-admit re-check: now that the client is in h.clients, every
	// future Apply broadcast reaches it — but one that fired between
	// the pre-stage Snapshot and admit did not. If the room's seq has
	// advanced past the pre-staged frame, stage a fresh snapshot so
	// the client catches up immediately. The cheap Seq() probe guards
	// the expensive full capture (view build + crash-dump rewrite) —
	// in the common no-race case this costs one mutex hop. Ordering
	// stays correct: the pre-staged frame is already first in the send
	// channel, this one queues behind it, and any concurrent broadcast
	// of the same seq is an idempotent duplicate (see Room.Snapshot's
	// no-bump notes).
	if preStaged && room.Seq() > preStagedSeq {
		stageSnapshot("post-admit catch-up")
	}
	// ADR 0211 §2: a person back at a game their bots were playing out
	// fast gets the table's own pace at once, not at the next sweep. A
	// spectator and an admin are not at the table.
	if room != nil && playerID != uuid.Nil && !binding.ReadOnly && !binding.Admin {
		room.SetPlayOut(false)
	}
	metrics.WSConnected(client.role())
	client.log.Info("ws client connected", "total", h.Count())

	go func() {
		defer h.wg.Done()
		client.writePump()
	}()
	go func() {
		defer h.wg.Done()
		client.readPump()
	}()
}

// resolveBinding extracts the Binding the incoming upgrade request
// should be bound to. If an authorizer is attached, it delegates
// entirely. Otherwise it parses the query string with permissive
// defaults (missing game resolves to the singleton room if any;
// missing player yields the zero UUID, i.e. spectator). The legacy
// no-auth path always returns ReadOnly = false — the read-only
// distinction only exists when an authorizer can certify a session
// as RoleSpectator.
func (h *Hub) resolveBinding(r *http.Request) (Binding, error) {
	if h.authorize != nil {
		return h.authorize.AuthorizeUpgrade(r)
	}
	q := r.URL.Query()
	var gameID uuid.UUID
	if raw := q.Get("game"); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			return Binding{}, errBadRequest("invalid game id")
		}
		gameID = id
	} else if mgr := h.loadManager(); mgr != nil {
		if only := mgr.Singleton(); only != nil {
			gameID = only.Game.ID
		}
	}
	// gameID == uuid.Nil is allowed here: it means "no game bound".
	// The ServeWS caller permits such connections but rejects any
	// subsequent action frame on them. Pings still work — that's the
	// S01 seam that legacy tests (TestPingRoundTrip etc.) exercise
	// without ever setting up a game.

	var playerID uuid.UUID
	if raw := q.Get("player"); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			return Binding{}, errBadRequest("invalid player id")
		}
		playerID = id
	}
	return Binding{GameID: gameID, PlayerID: playerID}, nil
}

// errBadRequest is a sentinel wrapper so statusFor can map auth
// errors back to their HTTP status. External packages (auth/lobby)
// wrap their own error shapes via this mechanism too — any error
// the authorizer returns is passed through statusFor unchanged.
type httpStatusError struct {
	code int
	msg  string
}

func (e *httpStatusError) Error() string { return e.msg }

func errBadRequest(msg string) error {
	return &httpStatusError{code: http.StatusBadRequest, msg: msg}
}

// StatusError wraps an error message with an HTTP status code that
// the hub will surface on a failed upgrade. Authorizers use this to
// distinguish "unauthenticated" (401) from "forbidden" (403) from
// "bad request" (400).
func StatusError(code int, msg string) error {
	return &httpStatusError{code: code, msg: msg}
}

// statusFor returns the HTTP status the hub should use when rejecting
// an upgrade with the given error. Unwrapped errors default to 400.
func statusFor(err error) int {
	var s *httpStatusError
	if errors.As(err, &s) {
		return s.code
	}
	return http.StatusBadRequest
}

// viewerIDForFilter converts a WS client's bound playerID into the
// viewerID string that protocol.FilterViewFor expects. A seated
// player's UUID stringifies as-is; a spectator / admin client's
// playerID is uuid.Nil, which stringifies to the all-zero UUID —
// NOT the empty string FilterViewFor documents as "no seat, show
// me the spectator view." Without this coercion, the zero-UUID
// string falls through the is-knower fast-path, every battlefield
// card gets redacted as "unknown", and the spectator sees empty
// tiles where the names and images should be. Bug #191 fix.
func viewerIDForFilter(playerID uuid.UUID, admin bool) string {
	if playerID == uuid.Nil {
		// #1588, ADR 0069's 2026-09-30 amendment: a seatless
		// connection is the admin (omniscient debug view, "") or a
		// spectator (public information only). Decided by the Admin
		// flag, not ReadOnly, so an unclassified connection defaults
		// to the restricted view.
		if admin {
			return ""
		}
		return protocol.SpectatorViewerID
	}
	return playerID.String()
}

// BroadcastState fans a lobby-applied state change out to every
// client connected to gameID. HTTP-side mutations (join, deck upload,
// start) bump seq via Room.ApplyExternal, but only the hub can reach
// the connected clients — without this call a player already sitting
// on the game page renders pre-mutation state until the next WS
// action happens to broadcast.
//
// This is the Broadcaster interface every caller outside this package
// (lobby, aiseat) is written against, and none of them holds a *Room —
// only a gameID and the seq their own Apply/ApplyExternal call
// returned. Rather than widen that interface with a generation
// parameter every implementation (including the test fakes in those
// packages) would have to grow, the room's generation is looked up
// here, from the one place that already has a manager. A gameID with
// no live room (a race with deletion) broadcasts generation 0, which
// is directly followed by a broadcast to no clients anyway — the
// lookup miss and the fan-out miss are the same race.
func (h *Hub) BroadcastState(gameID uuid.UUID, seq uint64, view protocol.GameView) {
	var generation uint64
	if m := h.loadManager(); m != nil {
		if room := m.Get(gameID); room != nil {
			generation = room.Generation()
		}
	}
	h.broadcastToRoom(gameID, seq, generation, view)
}

// BroadcastChat posts a server-originated chat line to every client on
// gameID. The counterpart to handleChat, which serves lines that came
// from a socket; this one serves lines that came from the server
// itself — today the S31 bot seats, which announce their
// improvisations and (behind a client setting) narrate their
// reasoning. Timestamp is stamped here when the caller left it empty
// so no call site has to remember the format.
//
// Best-effort by design: a marshal failure is logged and dropped
// rather than propagated. A bot's improvisation is already recorded in
// the replay log and the server log by the time this runs, so a lost
// frame costs the table its live notification, not the record.
func (h *Hub) BroadcastChat(gameID uuid.UUID, msg protocol.ChatPayload) {
	if gameID == uuid.Nil {
		return
	}
	if msg.Timestamp == "" {
		msg.Timestamp = time.Now().UTC().Format(time.RFC3339)
	}
	payload, err := json.Marshal(msg)
	if err != nil {
		h.log.Error("ws marshal server chat payload", "err", err)
		return
	}
	frame, err := json.Marshal(protocol.Frame{
		V:    protocol.Version,
		Kind: protocol.KindChat,
		// A fresh ID per line. handleChat echoes the sender's frame
		// ID, which a server-originated line has none of, and the
		// client keys its chat log by it — without this every bot
		// line would share the empty-string key.
		ID:      uuid.NewString(),
		Payload: payload,
	})
	if err != nil {
		h.log.Error("ws marshal server chat frame", "err", err)
		return
	}
	h.broadcastChat(gameID, frame)
}

// broadcastToRoom sends a per-client filtered snapshot frame to every
// currently connected client whose bound gameID matches. The hub's
// read lock prevents unregister from closing any client's send
// channel mid-broadcast, so the sends are always to open channels. A
// full send buffer disconnects the slow client rather than dropping
// the frame silently — see sendRaw for the same policy.
//
// The filter + marshal happens once per VIEWER, not once per client
// (#3823): a frame is a function of the view and the viewer ID
// FilterViewFor is given, so every client with the same viewer ID —
// every spectator, the admin's tabs, one player's two tabs — is sent
// the same bytes, built once. The bytes are read-only from here on
// (sendRaw queues them; the write pump only reads them), so sharing
// them is sharing a string. A client with a different viewer ID never
// sees another's frame: the memo is keyed by exactly the value the
// filter is.
func (h *Hub) broadcastToRoom(gameID uuid.UUID, seq uint64, generation uint64, view protocol.GameView) {
	start := time.Now()
	defer func() { metrics.WSBroadcast(time.Since(start)) }()
	if m := h.loadManager(); m != nil {
		view = h.stampPresence(m.Get(gameID), view)
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	type built struct {
		out outFrame
		err error
	}
	frames := make(map[string]built, 4)
	for c := range h.clients {
		if c.gameID != gameID {
			continue
		}
		viewer := viewerIDForFilter(c.playerID, c.admin)
		f, ok := frames[viewer]
		if !ok {
			var raw []byte
			raw, f.err = marshalSnapshotFrame(seq, generation, protocol.FilterViewFor(view, viewer))
			f.out = h.sharedFrame(raw)
			frames[viewer] = f
		}
		if f.err != nil {
			c.log.Error("marshal broadcast snapshot failed", "err", f.err)
			continue
		}
		c.sendOut(protocol.KindSnapshot, f.out)
	}
}

// broadcastChat sends a pre-marshalled chat frame to every client
// bound to the given game (including the originating sender, so their
// own client surfaces the canonical server-stamped message rather than
// echoing the unstamped local copy). Mirrors broadcastToRoom but skips
// the per-viewer filter step — chat is public within a room.
func (h *Hub) broadcastChat(gameID uuid.UUID, frame []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	out := h.sharedFrame(frame)
	for c := range h.clients {
		if c.gameID != gameID {
			continue
		}
		c.sendOut(protocol.KindChat, out)
	}
}

// marshalSnapshotFrame builds a ready-to-send JSON frame carrying the
// given seq/generation + view as a SnapshotPayload: the
// broadcast-after-action frame.
func marshalSnapshotFrame(seq uint64, generation uint64, view protocol.GameView) ([]byte, error) {
	return marshalSnapshotPayload(protocol.SnapshotPayload{Seq: seq, Generation: generation, Game: view})
}

// marshalSnapshotPayload is the one snapshot-frame construction, shared
// with the initial-snapshot-on-connect path.
func marshalSnapshotPayload(p protocol.SnapshotPayload) ([]byte, error) {
	payload, err := json.Marshal(p)
	if err != nil {
		return nil, err
	}
	return json.Marshal(protocol.Frame{
		V:       protocol.Version,
		Kind:    protocol.KindSnapshot,
		ID:      "",
		Payload: payload,
	})
}

// Client is one connected WebSocket peer. Each client owns two goroutines:
// a readPump for inbound frames and a writePump for outbound frames. The
// hub never writes to a client's socket directly — it pushes onto the
// client's send channel, and the writePump does the actual socket write.
// This is the canonical gorilla pattern and keeps concurrent writes safe.
type Client struct {
	hub  *Hub
	conn *websocket.Conn
	send chan outFrame
	log  *slog.Logger

	// gameID is the room this client is bound to for the lifetime of
	// the connection. Set at upgrade time from query string or
	// authorizer output; never changes.
	gameID uuid.UUID

	// playerID is the seat identity used for per-viewer visibility
	// filtering. uuid.Nil means "spectator" — every opponent hand is
	// hidden. Never changes across the connection's lifetime; to
	// switch seats, close and reconnect.
	playerID uuid.UUID

	// readOnly gates incoming `action` frames at the hub. When true,
	// any action / undo dispatch is rejected with bad_request before
	// reaching the room layer. Set from Binding.ReadOnly at upgrade
	// time. RoleSpectator sessions get readOnly=true; admin sessions
	// (including admin-spectator with no ?player=) keep readOnly=false
	// because admins need to drive state on a player's behalf. Added
	// in S11.
	readOnly bool

	// admin marks a connection authenticated as the server admin,
	// copied from Binding.Admin at upgrade time. PlayerID alone cannot
	// say it: an admin may bind to a seat with `?player=`, and then
	// looks exactly like that player. The host gates (ADR 0075 §2.1,
	// Room.CanManageTable) are the readers — nothing else on the hub
	// asks, because readOnly already covers "may this connection
	// mutate at all". Added in S35 (#1032).
	admin bool

	// userID and issuedAt are the session this connection was opened
	// with, copied from Binding. Read only by EvictUserSessions; the
	// hub makes no other decision on them.
	userID   uuid.UUID
	issuedAt time.Time

	// spectatorID, spectatorName and discordID are Binding's, kept for
	// Spectators and EvictSpectator (#3113).
	spectatorID   uuid.UUID
	spectatorName string
	discordID     string

	// connectedAt is when the hub admitted the connection (admit,
	// under h.mu), for the admin views' Live now (ADR 0124 §5). Read
	// only by LiveSockets, under the hub's read lock.
	connectedAt time.Time

	// legalMoves rate-limits legal_moves_request frames (ADR 0122
	// §6.1, legal_moves.go). Read goroutine only.
	legalMoves legalMovesLimiter

	// hidden is the latest `visibility` frame's answer (ADR 0162 §2,
	// presence.go): true while the client's tab is hidden. False until
	// the client says otherwise. Guarded by hub.mu.
	hidden bool

	// seatTab names the browser page behind this connection and
	// usedElsewhere is the last answer it was given (#9317,
	// seat_use.go). Guarded by hub.mu. heardAt is when it last sent
	// anything, a pong included, in Unix nanoseconds.
	seatTab       string
	usedElsewhere bool
	heardAt       atomic.Int64

	// feed is set on a socket bound to a feed instead of a game (the
	// draft, feed.go); feedDetach is what tells the feed it has gone.
	feed       Feed
	feedDetach func()

	// gone is set under hub.mu when unregister closes the send channel.
	// A goroutine that is not iterating hub.clients (the read pump, a
	// feed's own) checks it under the hub's read lock before it sends.
	gone bool

	// feedNext is the newest feed frame the writer has not taken, and
	// feedReady tells the writer there is one (#5698). A feed's frames
	// are its state, so a newer one replaces one not yet written instead
	// of queueing behind it in send: however far the writer falls
	// behind, a feed cannot fill the send buffer and drop its socket.
	// feedReady is nil on a game socket. feedNext is guarded by feedMu.
	feedMu    sync.Mutex
	feedNext  *feedFrame
	feedReady chan struct{}
}

// role is the connection's role label (ADR 0123 §3): seat, spectator
// or admin.
func (c *Client) role() string {
	if c.feed != nil {
		// A draft socket is always a seat of its draft.
		return metrics.RoleSeat
	}
	return metrics.WSRole(c.playerID != uuid.Nil, c.readOnly)
}

// binding reconstructs the Binding this connection was upgraded with,
// for the gates that ask Room a question about the whole connection
// rather than about one field of it (Room.CanManageTable). Keeping the
// reassembly in one place is what stops a caller building a Binding by
// hand and forgetting Admin — the field whose absence would silently
// turn a host gate into "any seat".
func (c *Client) binding() Binding {
	return Binding{
		GameID:   c.gameID,
		PlayerID: c.playerID,
		ReadOnly: c.readOnly,
		Admin:    c.admin,
		UserID:   c.userID,
		IssuedAt: c.issuedAt,

		SpectatorID:   c.spectatorID,
		SpectatorName: c.spectatorName,
		DiscordID:     c.discordID,
	}
}

func (c *Client) readPump() {
	defer func() {
		c.hub.unregister(c)
		_ = c.conn.Close()
		metrics.WSDisconnected(c.role())
		c.log.Info("ws client disconnected", "total", c.hub.Count())
	}()

	c.conn.SetReadLimit(maxMessageSize)
	_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		c.heardAt.Store(c.hub.now().UnixNano())
		return c.conn.SetReadDeadline(time.Now().Add(pongWait))
	})

	for {
		raw, err := readMessage(c.conn)
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				c.log.Warn("ws read error", "err", err)
			}
			return
		}
		c.heardAt.Store(c.hub.now().UnixNano())
		c.handleFrameContained(raw)
	}
}

// handleFrameContained is handleFrame with a panic outside the table's
// own lock (decoding, filtering, the fan-out) contained to this frame
// (ADR 0244). The table is charged for it: one that cannot be shown to
// its players is closed after MaxTablePanics.
func (c *Client) handleFrameContained(raw []byte) {
	if !contain.Do(c.log, metrics.PanicSocket, func() { c.handleFrame(raw) }, "game_id", c.gameID) {
		return
	}
	c.sendError("", protocol.CodeInternal, "something went wrong on the server")
	if c.feed != nil {
		return
	}
	if room := c.hub.resolveRoom(c); room != nil {
		room.NotePanic()
	}
}

func (c *Client) handleFrame(raw []byte) {
	var frame protocol.Frame
	if err := json.Unmarshal(raw, &frame); err != nil {
		metrics.WSFrame(metrics.FrameIn, metrics.FrameOther)
		c.sendError("", protocol.CodeBadJSON, "frame is not valid JSON")
		return
	}
	// An unknown kind is client-chosen text, which WSFrame counts as
	// other rather than as a label value.
	metrics.WSFrame(metrics.FrameIn, string(frame.Kind))
	if frame.V != protocol.Version {
		c.sendError(frame.ID, protocol.CodeBadVersion,
			"unsupported protocol version")
		return
	}

	if c.feed != nil {
		c.handleFeedFrame(frame)
		return
	}

	switch frame.Kind {
	case protocol.KindPing:
		c.handlePing(frame)
	case protocol.KindAction:
		c.handleAction(frame)
	case protocol.KindChat:
		c.handleChat(frame)
	case protocol.KindLegalMovesRequest:
		c.handleLegalMovesRequest(frame)
	case protocol.KindVisibility:
		c.handleVisibility(frame)
	default:
		c.sendError(frame.ID, protocol.CodeBadRequest,
			"unknown or unsupported kind")
	}
}

// handleChat decodes a client chat frame, re-stamps every server-
// authoritative field (author ID, author name, timestamp), and
// broadcasts the result to every other client bound to the same game.
// Chat does not mutate game state, so it bypasses Room.Apply entirely:
// no seq bump, no snapshot rebuild, no crash-recovery dump entry.
//
// Spectator/admin connections (no playerID) chat under the synthetic
// name "spectator" so the UI can still surface their voice without
// mis-attributing it to a seat.
func (c *Client) handleChat(frame protocol.Frame) {
	if c.gameID == uuid.Nil {
		c.sendError(frame.ID, protocol.CodeBadRequest, "chat requires a game binding")
		return
	}
	if len(frame.Payload) == 0 {
		c.sendError(frame.ID, protocol.CodeBadRequest, "chat frame missing payload")
		return
	}
	var in protocol.ChatPayload
	if err := json.Unmarshal(frame.Payload, &in); err != nil {
		c.sendError(frame.ID, protocol.CodeBadJSON, "chat payload is not valid JSON")
		return
	}
	text := strings.TrimSpace(in.Text)
	if text == "" {
		c.sendError(frame.ID, protocol.CodeBadRequest, "chat text is empty")
		return
	}
	if len(text) > protocol.MaxChatTextLen {
		c.sendError(frame.ID, protocol.CodeBadRequest, "chat text exceeds maximum length")
		return
	}
	if !c.allowChat(frame) {
		return
	}

	// Resolve author identity from server state, ignoring whatever the
	// client sent. A spectator (playerID == uuid.Nil) chats under a
	// synthetic name and an empty AuthorID — the client uses presence
	// of AuthorID to decide whether to apply seat-color styling.
	authorName := "spectator"
	authorID := ""
	room := c.hub.resolveRoom(c)
	if c.playerID != uuid.Nil {
		if room == nil {
			c.sendError(frame.ID, protocol.CodeInternal, "game is no longer available")
			return
		}
		if p := room.Game.PlayerByID(c.playerID); p != nil {
			authorName = p.Name
			authorID = c.playerID.String()
		}
	}

	// #2984: a listed word is masked before anyone sees the line, the
	// sender included, so what the table reads is what the report
	// excerpt holds. Masking rather than refusing: the rest of the
	// message still goes out and a false positive costs one word.
	text, _ = moderation.Chat(text)

	out := protocol.ChatPayload{
		AuthorID:   authorID,
		AuthorName: authorName,
		Text:       text,
		Timestamp:  time.Now().UTC().Format(time.RFC3339),
	}
	if room != nil {
		room.recordChatLine(ChatLine{ChatPayload: out, SpectatorID: c.spectatorID})
		// ADR 0211 §1: a seated person chatting keeps an unstarted
		// table open. A spectator and an admin do not.
		if authorID != "" && !c.admin {
			room.noteSeatedChat(c.playerID)
		}
	}
	payload, err := json.Marshal(out)
	if err != nil {
		c.log.Error("ws marshal chat payload", "err", err)
		c.sendError(frame.ID, protocol.CodeInternal, "failed to encode chat payload")
		return
	}
	// The client keys its chat log by the frame ID. A sender that sends
	// none (an AI agent seat's say tool does not) would give every line
	// the empty key, and the second one crashes the board (#3619).
	chatID := frame.ID
	if chatID == "" {
		chatID = uuid.NewString()
	}
	stamped, err := json.Marshal(protocol.Frame{
		V:       protocol.Version,
		Kind:    protocol.KindChat,
		ID:      chatID,
		Payload: payload,
	})
	if err != nil {
		c.log.Error("ws marshal chat frame", "err", err)
		c.sendError(frame.ID, protocol.CodeInternal, "failed to encode chat frame")
		return
	}
	c.hub.broadcastChat(c.gameID, stamped)
}

// handleAction decodes an action payload, dispatches it to the game
// via the actions package, and broadcasts a fresh snapshot to every
// client bound to the same game on success. Validation or dispatch
// errors come back as error frames to the originating client only.
//
// Dispatch + seq alloc + state capture are serialised under the
// room's mutex via Room.Apply, so two concurrent action frames cannot
// interleave their state changes or broadcast non-monotonic snapshots.
func (c *Client) handleAction(frame protocol.Frame) {
	// S11 spectator gate: read-only connections can't mutate state.
	// Reject before resolving the room so the path is cheap and the
	// client gets a single consistent error code regardless of what
	// they tried to send.
	if c.readOnly {
		c.sendError(frame.ID, protocol.CodeBadRequest, "spectator connections are read-only")
		return
	}
	if !c.paceAction(frame) {
		return
	}

	room := c.hub.resolveRoom(c)
	if room == nil {
		// Either the hub has no manager, or the client's game has
		// been evicted since upgrade. Either way is a server-state
		// problem, not a client mistake.
		c.sendError(frame.ID, protocol.CodeInternal, "game is no longer available")
		return
	}

	// ADR 0177 §6: while a bot stands in for this seat, the bot plays
	// it. A player who has come back only takes over by pressing Take
	// it back, so opening the table to look never plays a move by
	// accident, and the seat is never driven twice. The admin is not
	// held to it.
	if !c.admin && c.playerID != uuid.Nil && room.StandIn(c.playerID) {
		c.sendError(frame.ID, protocol.CodeStandIn,
			"a bot is playing your seat while you were away; take it back to play again")
		return
	}

	// An explicit JSON `null` payload has len > 0 but unmarshals into
	// the zero-value ActionPayload, which would then fall through the
	// Dispatch switch with an empty Type and produce a cryptic
	// "unknown action type" error. Treat `null` the same as an absent
	// payload: it's a malformed request.
	if len(frame.Payload) == 0 || bytes.Equal(bytes.TrimSpace(frame.Payload), []byte("null")) {
		c.sendError(frame.ID, protocol.CodeBadRequest, "action frame missing payload")
		return
	}
	var payload protocol.ActionPayload
	if err := json.Unmarshal(frame.Payload, &payload); err != nil {
		c.sendError(frame.ID, protocol.CodeBadJSON, "action payload is not valid JSON")
		return
	}

	// `undo` is a room-level operation, not a game mutation: it pops
	// the room's undo stack and restores the previous game state.
	// Special-cased here (rather than routed through actions.Dispatch)
	// because Dispatch only has access to *game.Game, not the room
	// that owns the history. The room layer enforces caller gates
	// (top-of-stack must be your own action; you must have undo
	// budget remaining); admin sessions (playerID == uuid.Nil)
	// bypass both.
	if payload.Type == "undo" {
		caller := c.playerID
		// ADR 0057: once the game has ended only the admin may undo,
		// and an admin bound to a seat is still the admin. The room
		// reads uuid.Nil as the admin.
		if c.admin && room.Game.CurrentState() == game.StateEnded {
			caller = uuid.Nil
		}
		undo := room.UndoBy
		if boolParam(payload.Params, "past_automatic") {
			undo = room.UndoPastAutomaticBy
		}
		view, seq, err := undo(caller, c.admin)
		if err != nil {
			switch {
			case errors.Is(err, ErrNothingToUndo):
				c.sendError(frame.ID, protocol.CodeBadRequest, "nothing to undo")
			case errors.Is(err, ErrGameOverUndo):
				c.sendError(frame.ID, protocol.CodeBadRequest,
					"the game is over — only the admin can undo past its end")
			case errors.Is(err, ErrUndoPastBot):
				c.sendError(frame.ID, protocol.CodeBadRequest,
					"a bot has acted since — a bot's move can't be taken back")
			case errors.Is(err, ErrUndoTooDeep):
				c.sendError(frame.ID, protocol.CodeBadRequest,
					"undo only goes back 8 actions")
			case errors.Is(err, ErrNotYourUndo):
				c.sendError(frame.ID, protocol.CodeBadRequest,
					"you can only undo your own most recent action")
			case errors.Is(err, ErrUndoPastSecretVote):
				c.sendError(frame.ID, protocol.CodeBadRequest,
					"that action revealed a secret vote and can't be taken back")
			case errors.Is(err, game.ErrNoUndosRemaining):
				c.sendError(frame.ID, protocol.CodeBadRequest,
					"no undos remaining this turn")
			case errors.Is(err, ErrTablePanicked), errors.Is(err, ErrTableClosedByPanic):
				code, msg := classifyActionError(err)
				c.sendError(frame.ID, code, msg)
			default:
				c.sendError(frame.ID, protocol.CodeInternal, err.Error())
			}
			return
		}
		generation := room.Generation()
		c.hub.broadcastToRoom(room.Game.ID, seq, generation, view)
		// ADR 0122 §6.4: after the snapshot, to this connection only.
		c.sendAck(frame.ID, seq, generation)
		c.log.Debug("undo applied", "seq", seq, "caller", c.playerID)
		return
	}

	action, err := actions.Decode(payload.Type, payload.Player, payload.Params)
	if err != nil {
		c.sendError(frame.ID, protocol.CodeBadRequest, err.Error())
		return
	}
	// Stamp the authenticated caller so per-seat gates in Dispatch
	// (pass_priority, pass_turn) can validate that the sender is
	// actually the seat allowed to act. uuid.Nil here means admin or
	// spectator — gated branches let those through unchanged.
	action.Caller = c.playerID
	// An admin connection keeps the admin card overrides even while it
	// plays as a seat (actions.overrideCaller, ADR 0110 §3).
	action.Admin = c.admin

	// ADR 0075 §2.3: the table's rules belong to the table's host (and
	// the server admin), not to whoever thinks of it first. Both verbs
	// that change them are gated here rather than in actions.Dispatch,
	// because Dispatch sees only a *game.Game and a caller ID — it
	// cannot tell the admin from the seat they are bound to, and it
	// has no handle on the room that knows who hosts.
	if isTableSettingsAction(action.Type) {
		if !room.CanManageTable(c.binding()) {
			c.sendError(frame.ID, protocol.CodeBadRequest,
				"only the table host or the server admin may change table settings")
			return
		}
		// ADR 0222 §1: the format is chosen when the table is made.
		// The lobby's settings door may still change it before a seat
		// has a deck; this door has no seat list to ask, so it never
		// changes it.
		if changesFormat(room.Game.TableSettingsSnapshot(), action) {
			c.sendError(frame.ID, protocol.CodeBadRequest, "the format is chosen when the table is made")
			return
		}
		// Seam S7-32: likewise turning Casual off in the lobby, which
		// the lobby's door refuses once a seat has a deck; this door has
		// no seat list to ask. After Start the engine refuses any change.
		if room.Game.CurrentState() == game.StateLobby && turnsOffCasual(room.Game.TableSettingsSnapshot(), action) {
			c.sendError(frame.ID, protocol.CodeBadRequest, "Casual is turned off in the lobby's table settings")
			return
		}
		// …and NOT through Apply: a settings change is not a play, so
		// it mints no undo entry. Otherwise lowering the undo limit
		// could be taken back with the undo it was meant to stop, and
		// a later undo would rewind the table to before the change.
		// (Game.RestoreFrom already carries Settings forward for the
		// same reason.)
		view, seq, err := room.ApplyExternalAction(c.actionTag(action.Type), func() error {
			return actions.Dispatch(room.Game, action)
		})
		if err != nil {
			code, msg := classifyActionError(err)
			c.sendError(frame.ID, code, msg)
			return
		}
		generation := room.Generation()
		c.hub.broadcastToRoom(room.Game.ID, seq, generation, view)
		// ADR 0122 §6.4: after the snapshot, to this connection only.
		c.sendAck(frame.ID, seq, generation)
		c.log.Debug("table settings changed", "type", payload.Type, "seq", seq)
		return
	}

	// ADR 0121 §3: "Roll for everyone left" belongs to the host, as
	// the table settings do, and for the same reason it is gated here:
	// only the room knows who hosts.
	if action.Type == actions.TypeHostRollRemaining && !room.CanManageTable(c.binding()) {
		c.sendError(frame.ID, protocol.CodeBadRequest,
			"only the table host or the server admin may roll for everyone left")
		return
	}

	// ADR 0121 §5: one table roll per seat per 2 s, so a held-down
	// button cannot push the game's history out of the log. The seat is
	// the one rolling (the admin may roll for any seat, and is limited
	// as that seat). A roll the game then refuses gives its slot back.
	releaseTableRoll := func() {}
	if action.Type == actions.TypeRollTableDie && action.Player != uuid.Nil {
		release, ok := room.tableRolls.reserve(action.Player)
		if !ok {
			c.sendError(frame.ID, protocol.CodeBadRequest, tableRollTooSoon)
			return
		}
		releaseTableRoll = release
	}

	// #9317: a pass that names its snapshot is one the client made by
	// itself, and only the device used last makes those. This one left
	// before it heard that it isn't.
	if action.Type == actions.TypePassPriority && payload.IfSeq != nil && c.hub.passesElsewhere(c) {
		c.sendError(frame.ID, protocol.CodeUsedElsewhere, "your other tab or device is the one passing for you")
		return
	}

	// ADR 0121 §3: the opening roll's verbs, a table roll, and anything
	// sent while the roll is open, mint no undo entry.
	tag := c.actionTag(action.Type)
	tag.AutoPass = action.Type == actions.TypePassPriority && boolParam(payload.Params, "automatic")
	apply := func(fn func() error) (protocol.GameView, uint64, error) {
		return room.ApplyAction(tag, fn)
	}
	if actions.MintsNoUndo(room.Game, action.Type) {
		apply = func(fn func() error) (protocol.GameView, uint64, error) {
			return room.ApplyExternalAction(tag, fn)
		}
	}
	view, seq, err := apply(func() error {
		// #8774: checked here, under the room lock, so nothing can move
		// the table between the check and the pass.
		if action.Type == actions.TypePassPriority && payload.IfSeq != nil && *payload.IfSeq != room.seq {
			return errStaleSeq
		}
		return actions.Dispatch(room.Game, action)
	})
	if err != nil {
		releaseTableRoll()
		// S15: the structured insufficient_mana error carries the
		// missing-symbols slice so the client's "Override strict
		// mode for this cast" toast knows what's short. Surface it
		// before the generic classifier flattens the wire.
		// ADR 0080: an unpaid attack tax WRAPS the payer's
		// *InsufficientManaError, so it has to be recognised before
		// the branch below — otherwise a refused declaration would
		// surface as "insufficient mana to cast" with the client's
		// force_cast override offered for an attack, which has no
		// override and never should.
		if body, ok := attackTaxPayload(err); ok {
			c.sendErrorPayload(frame.ID, body)
			return
		}
		// ADR 0221: an unpaid block tax wraps the payer's error the
		// same way, so it is recognised here for the same reason.
		if body, ok := blockTaxPayload(err); ok {
			c.sendErrorPayload(frame.ID, body)
			return
		}
		// #6190: an unpaid NON-MANA cost to attack or block carries the
		// clause and the creature it is about, so the dock can open the
		// right picker instead of showing a bare refusal.
		if body, ok := combatCostPayload(err); ok {
			c.sendErrorPayload(frame.ID, body)
			return
		}
		// #3855: a waived payment something reads asks what was paid
		// on paper, with the shortfall, before anything was paid.
		var pp *game.PaperPaymentRequiredError
		if errors.As(err, &pp) {
			c.sendErrorPayload(frame.ID, paperPaymentPayload(pp, payload))
			return
		}
		var im *game.InsufficientManaError
		if errors.As(err, &im) {
			cardID := ""
			if payload.Type == "cast_spell" {
				var cp struct {
					InstanceID string `json:"instance_id"`
				}
				_ = json.Unmarshal(payload.Params, &cp)
				cardID = cp.InstanceID
			}
			c.sendErrorPayload(frame.ID, protocol.ErrorPayload{
				Code:    protocol.CodeInsufficientMana,
				Message: insufficientManaMessage(payload.Type),
				Missing: im.Missing,
				CardID:  cardID,
			})
			return
		}
		// ADR 0045 addendum Decision 8: a refused block carries its
		// reason token, the blocker, and a sentence addressed to the
		// caller ("… and you control an Island").
		if body, ok := blockRefusalPayload(err, c.playerID); ok {
			c.sendErrorPayload(frame.ID, body)
			return
		}
		// #1507: an attack refused for a CR 508.1c count limit, with
		// its sentence addressed to the caller.
		if body, ok := attackLimitPayload(err, c.playerID); ok {
			c.sendErrorPayload(frame.ID, body)
			return
		}
		// #1571: a declaration or pass refused for a CR 508.1d
		// requirement, with its sentence addressed to the caller.
		if body, ok := attackRequirementPayload(err, c.playerID); ok {
			c.sendErrorPayload(frame.ID, body)
			return
		}
		// ADR 0224: a declaration refused for an illegal band.
		if body, ok := attackBandPayload(err); ok {
			c.sendErrorPayload(frame.ID, body)
			return
		}
		code, msg := classifyActionError(err)
		c.sendError(frame.ID, code, msg)
		return
	}
	generation := room.Generation()
	c.hub.broadcastToRoom(room.Game.ID, seq, generation, view)
	// ADR 0122 §6.4: after the snapshot, to this connection only.
	c.sendAck(frame.ID, seq, generation)
	c.log.Debug("action dispatched", "type", payload.Type, "seq", seq)
}

// actionTag labels this connection's action for cmdctrl_actions_total:
// its seat (which also stamps the undo entry, as Apply's caller did)
// and whether it is an admin connection.
func (c *Client) actionTag(t actions.Type) ActionTag {
	return ActionTag{Type: t, Actor: c.playerID, Admin: c.admin}
}

// boolParam reads one true-or-absent flag the hub acts on itself. Params
// that do not parse are false: actions.Dispatch owns refusing those.
func boolParam(params json.RawMessage, key string) bool {
	var m map[string]json.RawMessage
	if json.Unmarshal(params, &m) != nil {
		return false
	}
	return string(m[key]) == "true"
}

// isTableSettingsAction reports whether an action type changes
// Game.Settings (ADR 0075 §2.3). The two members share one gate and
// one non-undoable apply path; set_undo_limit is the deprecated
// one-field alias for set_table_settings, so treating it any
// differently would leave the old verb as the way around the new gate.
func isTableSettingsAction(t actions.Type) bool {
	return t == actions.TypeSetTableSettings || t == actions.TypeSetUndoLimit
}

// changesFormat reports whether a table-settings action names a format
// other than the table's (ADR 0222 §1). A patch that does not parse is
// left to Dispatch to refuse.
func changesFormat(current game.TableSettings, action actions.Action) bool {
	if action.Type != actions.TypeSetTableSettings {
		return false
	}
	var p game.SettingsPatch
	if err := json.Unmarshal(action.Params, &p); err != nil || p.Format == nil {
		return false
	}
	return p.Format.Spec().Format != current.EffectiveFormat()
}

// turnsOffCasual reports whether a table-settings action turns the
// Casual option off at a table that has it (seam S7-32). A patch that
// does not parse is left to Dispatch to refuse.
func turnsOffCasual(current game.TableSettings, action actions.Action) bool {
	if action.Type != actions.TypeSetTableSettings || !current.Casual {
		return false
	}
	var p game.SettingsPatch
	if err := json.Unmarshal(action.Params, &p); err != nil || p.Casual == nil {
		return false
	}
	return !*p.Casual
}

// errStaleSeq refuses a pass decided on a snapshot the table has moved on
// from (protocol.CodeStaleSeq).
var errStaleSeq = errors.New("ws: the table has moved past the named seq")

// classifyActionError maps a dispatch-time error from the game or
// actions package to a wire error code + clean client-facing message.
// Internal package prefixes (`game:`, `actions:`) are stripped from
// the message so the wire surface doesn't leak Go module layout, and
// sentinel errors that reflect server state problems get the
// `internal` code instead of `bad_request`.
func classifyActionError(err error) (code, message string) {
	if err == nil {
		return "", ""
	}
	// Server-state errors: the client's request is well-formed, but
	// the game is in a state that can't satisfy it. Report as internal
	// so clients don't treat it as "your input was malformed".
	switch {
	case errors.Is(err, errStaleSeq):
		return protocol.CodeStaleSeq, "the table moved on before that pass arrived"
	case errors.Is(err, ErrTablePanicked):
		// ADR 0244: the action was undone, so the table is where this
		// player last saw it, and trying something else is safe.
		return protocol.CodeInternal, "something went wrong on the server, so nothing changed at the table; try something else"
	case errors.Is(err, ErrTableClosedByPanic):
		return protocol.CodeInternal, "the table was closed after a server error; its last save is kept"
	case errors.Is(err, game.ErrGameNotActive):
		return protocol.CodeInternal, "game is not in active state"
	case errors.Is(err, game.ErrZoneEmpty):
		// e.g. draw_card on an empty library — the player has lost
		// (state-based action) but S03 doesn't enforce that, so the
		// action is well-formed but unsatisfiable.
		return protocol.CodeInternal, "zone is empty"
	case errors.Is(err, game.ErrPlayerEliminated):
		return protocol.CodeBadRequest, "player is already eliminated"
	case errors.Is(err, actions.ErrNotPriorityHolder):
		return protocol.CodeBadRequest, "you do not hold priority"
	case errors.Is(err, actions.ErrNotActivePlayer):
		return protocol.CodeBadRequest, "you are not the active player"
	case errors.Is(err, actions.ErrPlayerCallerMismatch):
		return protocol.CodeBadRequest, "you cannot act on another player's behalf"
	case errors.Is(err, actions.ErrNotTurnOrPriority):
		return protocol.CodeBadRequest, "only the active player or the priority holder can do that"
	case errors.Is(err, actions.ErrNotVoteInitiator):
		return protocol.CodeBadRequest, "only the player who called the vote can end it"
	case errors.Is(err, game.ErrVoteAlreadyOpen):
		return protocol.CodeBadRequest, "a vote is already open"
	case errors.Is(err, game.ErrVoteTooLong):
		return protocol.CodeBadRequest, "a vote takes a question of up to 120 characters and up to 10 options of up to 40 characters each"
	case errors.Is(err, actions.ErrMarkerNotYours):
		return protocol.CodeBadRequest, "you can only take this marker for yourself, or release it while you hold it"
	case errors.Is(err, game.ErrCardCallerMismatch):
		return protocol.CodeBadRequest, "you do not control that card"
	case errors.Is(err, game.ErrWrongStep):
		return protocol.CodeBadRequest, "action is not legal in the current step"
	case errors.Is(err, game.ErrNotACreature):
		return protocol.CodeBadRequest, "card is not a creature"
	case errors.Is(err, game.ErrAttackersAlreadyDeclared):
		return protocol.CodeBadRequest, "attackers have already been declared this combat"
	case errors.Is(err, game.ErrNotDefending):
		// #1279: finish_blocks from a seat nothing is attacking.
		return protocol.CodeBadRequest, "you are not a defending player this combat"
	case errors.Is(err, game.ErrUnparseableCost):
		// #289: the card's cost is one the parser can't read. Split
		// and adventure cards used to import the joined
		// "{1}{R} // {1}{U}"; since the multi-face model (#357, ADR
		// 0034) the importer materialises face 0's own cost, so this
		// is now the guard for any cost nothing upstream normalised.
		// The engine can't know what such a card costs — say so
		// rather than let it guess, and keep the parser detail in the
		// message so the report names the card.
		return protocol.CodeBadRequest,
			"this card's mana cost can't be read, so it can't be cast yet — " +
				strings.TrimPrefix(err.Error(), "game: ")
	case errors.Is(err, game.ErrCantPayTargetTax):
		// #3860, CR 601.2f: a permanent adds life to the cost of a spell
		// that targets it (Terror of the Peaks) and the caster can't pay
		// it. The refusal names the permanent and the life; the picker's
		// per-target note (legal_targets.life_taxes) is the same figure,
		// so the client should never reach this and a stale click does.
		return protocol.CodeBadRequest,
			"you can't cast that — " + strings.TrimPrefix(err.Error(), "game: can't pay what targeting costs: ")
	case errors.Is(err, game.ErrInvalidFace):
		// ADR 0034: the client asked for a printed face this card
		// does not offer. Either a stale client sending a face for a
		// single-faced card, or an attempt at a transform card's
		// back — which is reached by transforming the permanent, not
		// by casting it (CR 712.11).
		return protocol.CodeBadRequest,
			"that isn't a face you can play on this card"
	case errors.Is(err, game.ErrIllegalBlock):
		// ADR 0045 addendum Decision 8. The hub sends the structured
		// frame (blockRefusalPayload) before reaching this classifier;
		// this arm is the same code and a viewer-neutral sentence for
		// any other caller, and for a bare ErrIllegalBlock with no
		// refusal attached.
		body, _ := blockRefusalPayload(err, uuid.Nil)
		return body.Code, body.Message
	case errors.Is(err, game.ErrAttackLimit):
		// #1507. The hub sends the structured frame
		// (attackLimitPayload) before reaching this classifier; this
		// arm is the same code and a viewer-neutral sentence for any
		// other caller.
		body, _ := attackLimitPayload(err, uuid.Nil)
		return body.Code, body.Message
	case errors.Is(err, game.ErrAttackRequirement):
		// #1571. The hub sends the structured frame
		// (attackRequirementPayload) before reaching this classifier;
		// this arm is the same code and a viewer-neutral sentence.
		body, _ := attackRequirementPayload(err, uuid.Nil)
		return body.Code, body.Message
	case errors.Is(err, game.ErrIllegalBand):
		// ADR 0224, the same shape.
		body, _ := attackBandPayload(err)
		return body.Code, body.Message
	case errors.Is(err, game.ErrAttackTaxUnpaid):
		// ADR 0080. The hub sends the structured frame
		// (attackTaxPayload) before reaching this classifier; this arm
		// is the same code and the same sentence for any other caller.
		body, _ := attackTaxPayload(err)
		return body.Code, body.Message
	case errors.Is(err, game.ErrBlockTaxUnpaid):
		// ADR 0221, attackTaxPayload's arm one step over.
		body, _ := blockTaxPayload(err)
		return body.Code, body.Message
	case errors.Is(err, game.ErrCombatCostUnpaid):
		// #6190, the same shape for a cost paid in permanents.
		body, _ := combatCostPayload(err)
		return body.Code, body.Message
	case errors.Is(err, game.ErrLandDropUnavailable):
		// #500: the player is out of land plays for the turn. The
		// allowance is not always one (Exploration, a one-turn
		// grant), so the sentence names the state rather than the
		// rule, and the seat's land_drops_per_turn /
		// lands_played_this_turn on the wire carry the numbers.
		return protocol.CodeBadRequest,
			"you've already played all the lands you can this turn"
	case errors.Is(err, game.ErrCantPlayLand):
		// ADR 0109 §4, CR 101.2: something SAID NO to this land play — a
		// static on a permanent (Territorial Dispute, City in a Bottle)
		// or a "this turn" record (Turf Wound). The refusal carries the
		// printed clause, and the land's `cant_cast` is the same gate's
		// answer, so the client should never reach this; arriving here
		// means the board changed between the snapshot and the click.
		return protocol.CodeBadRequest,
			"you can't play that land right now — " + strings.TrimPrefix(err.Error(), "game: ")
	case errors.Is(err, game.ErrCantCast):
		// #760, ADR 0073 §7: something SAID NO to this cast — a
		// static on a permanent (Rule of Law, Grafdigger's Cage) or
		// the spell's own "cast only if" condition. The refusal
		// carries the printed clause, so the toast names the card
		// rather than the rule, and stripping the "game: " prefix
		// leaves exactly that sentence.
		//
		// The client should never reach this: `cant_cast` on the card
		// view is the same gate's answer, and the cast button is
		// greyed. Arriving here means the board changed between the
		// snapshot and the click, which is the case worth wording
		// properly.
		return protocol.CodeBadRequest,
			"you can't cast that right now — " + strings.TrimPrefix(err.Error(), "game: ")
	case errors.Is(err, game.ErrChoiceSetRejected):
		// #624: the picks were individually fine but the card's rule
		// about them as a set refused them. The prompt stays open, so
		// this sentence is what the client's modal shows while the
		// player chooses again.
		return protocol.CodeBadRequest,
			"that selection doesn't meet the card's condition — check its text and choose again"
	}
	// Everything else is traceable to a client-supplied input — bad
	// player ID, bad card ID, bad zone, unknown action type, etc.
	msg := err.Error()
	msg = strings.TrimPrefix(msg, "game: ")
	msg = strings.TrimPrefix(msg, "actions: ")
	return protocol.CodeBadRequest, msg
}

// blockRefusalPayload builds the `illegal_block` error frame for a
// refused block (ADR 0045 addendum Decision 8): the reason token, the
// blocker's instance ID, and the engine's sentence addressed to
// `viewer`. ok is false for any error that is not a block refusal.
//
// The sentence is built by the engine from the refusal it already
// computed, so the client never re-derives a block rule (ADR 0045 §6).
func blockRefusalPayload(err error, viewer uuid.UUID) (protocol.ErrorPayload, bool) {
	if !errors.Is(err, game.ErrIllegalBlock) {
		return protocol.ErrorPayload{}, false
	}
	var br *game.BlockRefusedError
	if !errors.As(err, &br) {
		return protocol.ErrorPayload{
			Code:    protocol.CodeIllegalBlock,
			Message: "that creature can't block that attacker",
		}, true
	}
	body := protocol.ErrorPayload{
		Code:    protocol.CodeIllegalBlock,
		Message: br.Sentence(viewer),
		Reason:  string(br.Reason),
	}
	if br.Blocker != uuid.Nil {
		body.CardID = br.Blocker.String()
	}
	return body, true
}

// insufficientManaMessage is the sentence an `insufficient_mana` frame
// carries. An activated ability refused for want of mana (#1296: the
// client now asks the engine to charge activations when the player
// enforces mana) is not a cast, and "insufficient mana to cast" on an
// Equip click reads as a bug of its own. The frame carries no card_id
// for an activation, so the cast-only "Cast anyway" override stays
// away from it.
func insufficientManaMessage(actionType string) string {
	if actionType == "activate_ability" {
		return "insufficient mana to activate that ability"
	}
	return "insufficient mana to cast"
}

// attackLimitPayload builds the `illegal_attack` error frame for a
// declaration refused by a CR 508.1c count limit (#1507, ADR 0045
// Decision 45): reason `attack_limit`, a creature from the refused
// declaration the limit counts in card_id, and the engine's sentence
// addressed to `viewer` ("… can attack you each combat (Crawlspace)").
// ok is false for any error that is not an attack-limit refusal.
func attackLimitPayload(err error, viewer uuid.UUID) (protocol.ErrorPayload, bool) {
	if !errors.Is(err, game.ErrAttackLimit) {
		return protocol.ErrorPayload{}, false
	}
	body := protocol.ErrorPayload{
		Code:    protocol.CodeIllegalAttack,
		Message: "more creatures would attack than an effect allows this combat",
		Reason:  protocol.AttackRefusalLimit,
	}
	var le *game.AttackLimitError
	if errors.As(err, &le) {
		body.Message = le.Sentence(viewer)
		if le.Attacker != uuid.Nil {
			body.CardID = le.Attacker.String()
		}
	}
	return body, true
}

// attackRequirementPayload builds the `illegal_attack` error frame for
// a declaration — or the active player's pass that ends it — refused
// by CR 508.1d (#1571): reason `attack_requirement`, the creature
// carrying the requirement in card_id, and the engine's sentence
// addressed to `viewer` ("Grizzly Bears is goaded by you and must
// attack a player other than you if able."). ok is false for any error
// that is not a requirement refusal.
func attackRequirementPayload(err error, viewer uuid.UUID) (protocol.ErrorPayload, bool) {
	if !errors.Is(err, game.ErrAttackRequirement) {
		return protocol.ErrorPayload{}, false
	}
	body := protocol.ErrorPayload{
		Code:    protocol.CodeIllegalAttack,
		Message: "a creature must attack this combat if able",
		Reason:  protocol.AttackRefusalRequirement,
	}
	var re *game.AttackRequirementError
	if errors.As(err, &re) {
		body.Message = re.Sentence(viewer)
		if re.Attacker != uuid.Nil {
			body.CardID = re.Attacker.String()
		}
	}
	return body, true
}

// attackBandPayload builds the `illegal_attack` error frame for a
// declaration refused for a band that breaks CR 702.22c-d (ADR 0224):
// reason `band`, a creature of the band in card_id, and the engine's
// sentence. ok is false for any other error.
func attackBandPayload(err error) (protocol.ErrorPayload, bool) {
	if !errors.Is(err, game.ErrIllegalBand) {
		return protocol.ErrorPayload{}, false
	}
	body := protocol.ErrorPayload{
		Code:    protocol.CodeIllegalAttack,
		Message: "that band can't be formed",
		Reason:  protocol.AttackRefusalBand,
	}
	var be *game.BandRefusedError
	if errors.As(err, &be) {
		body.Message = be.Sentence()
		if be.Attacker != uuid.Nil {
			body.CardID = be.Attacker.String()
		}
	}
	return body, true
}

// attackTaxPayload builds the `attack_tax_unpaid` error frame for a
// declaration refused for want of its CR 508.1h cost (ADR 0080,
// #1063): the whole price as a cost string in Reason, and the symbols
// the pool and the tapper together could not cover in Missing. ok is
// false for any error that is not an unpaid attack tax.
//
// No CardID: the refusal is about the DECLARATION, not about one
// creature, and a bulk swing has no single card to point at. Nothing
// was staged, so there is nothing for the client to correlate with
// either.
// paperPaymentPayload is the paper_payment_required frame (#3855): the
// shortfall slot by slot, and the card the refused action was about —
// the spell for a cast_spell, the ability's source for an
// activate_ability — so the client can find the payload to re-send.
func paperPaymentPayload(pp *game.PaperPaymentRequiredError, payload protocol.ActionPayload) protocol.ErrorPayload {
	var cp struct {
		InstanceID   string `json:"instance_id"`
		SourceCardID string `json:"source_card_id"`
	}
	_ = json.Unmarshal(payload.Params, &cp)
	if cp.InstanceID == "" {
		cp.InstanceID = cp.SourceCardID
	}
	prompt := &protocol.PaperPaymentPrompt{ArtifactSources: pp.ArtifactSources}
	for _, s := range pp.Slots {
		prompt.Slots = append(prompt.Slots, protocol.PaperPaymentSlot{Symbol: s.Symbol, Options: s.Options, Count: s.Count, X: s.X})
	}
	return protocol.ErrorPayload{
		Code:         protocol.CodePaperPaymentRequired,
		Message:      "say what you paid outside your mana pool",
		CardID:       cp.InstanceID,
		PaperPayment: prompt,
	}
}

// combatCostPayload builds the `combat_cost_unpaid` error frame for a
// declaration refused for want of a NON-MANA cost (#6190, CR 508.1h /
// 509.1d): the clause as the card prints it in Reason and the creature
// it is about in CardID, so the dock can open the picker that pays it.
// ok is false for any other error.
//
// Nothing was staged, tapped, sacrificed or returned, so there is
// nothing for the client to take back — only a cost to name and the
// declaration to send again.
func combatCostPayload(err error) (protocol.ErrorPayload, bool) {
	if !errors.Is(err, game.ErrCombatCostUnpaid) {
		return protocol.ErrorPayload{}, false
	}
	body := protocol.ErrorPayload{
		Code:    protocol.CodeCombatCostUnpaid,
		Message: "you haven't paid what it costs to attack or block",
	}
	var ce *game.CombatCostUnpaidError
	if errors.As(err, &ce) {
		body.Reason = ce.Clause
		body.Message = ce.Sentence()
		if ce.Creature != uuid.Nil {
			body.CardID = ce.Creature.String()
		}
	}
	return body, true
}

func attackTaxPayload(err error) (protocol.ErrorPayload, bool) {
	if !errors.Is(err, game.ErrAttackTaxUnpaid) {
		return protocol.ErrorPayload{}, false
	}
	body := protocol.ErrorPayload{
		Code:    protocol.CodeAttackTaxUnpaid,
		Message: "you can't pay what it costs to attack",
	}
	var te *game.AttackTaxUnpaidError
	if errors.As(err, &te) && te.Cost != "" {
		body.Reason = te.Cost
		body.Message = "attacking costs " + te.Cost + " and you can't pay it"
	}
	var im *game.InsufficientManaError
	if errors.As(err, &im) {
		body.Missing = im.Missing
	}
	return body, true
}

// blockTaxPayload builds the `block_tax_unpaid` error frame for a
// finish_blocks (or pending defender's pass) refused for want of the
// CR 509.1d cost (ADR 0221, #5375): the whole price in Reason, the
// uncovered symbols in Missing. ok is false for any other error.
func blockTaxPayload(err error) (protocol.ErrorPayload, bool) {
	if !errors.Is(err, game.ErrBlockTaxUnpaid) {
		return protocol.ErrorPayload{}, false
	}
	body := protocol.ErrorPayload{
		Code:    protocol.CodeBlockTaxUnpaid,
		Message: "you can't pay what it costs to block",
	}
	var te *game.BlockTaxUnpaidError
	if errors.As(err, &te) && te.Cost != "" {
		body.Reason = te.Cost
		body.Message = "blocking costs " + te.Cost + " and you can't pay it — take a block back or make more mana"
	}
	var im *game.InsufficientManaError
	if errors.As(err, &im) {
		body.Missing = im.Missing
	}
	return body, true
}

func (c *Client) handlePing(frame protocol.Frame) {
	var in protocol.PingPayload
	if len(frame.Payload) > 0 {
		if err := json.Unmarshal(frame.Payload, &in); err != nil {
			c.sendError(frame.ID, protocol.CodeBadJSON, "ping payload is not valid JSON")
			return
		}
	}
	out := protocol.PongPayload{
		Msg:        in.Msg,
		ServerTime: time.Now().UTC().Format(time.RFC3339),
	}
	payload, err := json.Marshal(out)
	if err != nil {
		c.sendError(frame.ID, protocol.CodeInternal, "failed to encode pong payload")
		return
	}
	c.sendFrame(protocol.Frame{
		V:       protocol.Version,
		Kind:    protocol.KindPong,
		ID:      frame.ID,
		Payload: payload,
	})
}

func (c *Client) sendFrame(f protocol.Frame) {
	raw, err := json.Marshal(f)
	if err != nil {
		c.log.Error("ws marshal frame", "err", err)
		return
	}
	c.sendRaw(f.Kind, raw)
}

// sendRaw enqueues a pre-marshalled frame of protocol kind kind on the
// client's send channel. A full buffer disconnects the client rather
// than dropping the frame silently — letting the pong for a ping, or
// the snapshot for an action, be quietly dropped would mask real bugs.
// kind is what cmdctrl_ws_frames_total counts a queued frame under,
// and cmdctrl_ws_sent_bytes_total its length (ADR 0205).
//
// A frame for a client the hub has dropped is discarded. EvictSpectator
// unregisters from the lobby's goroutine, so the send channel can close
// while the read pump is answering a frame, and a send then would panic.
// The read lock is held across the send. Caller must NOT hold hub.mu.
func (c *Client) sendRaw(kind protocol.Kind, raw []byte) {
	c.hub.mu.RLock()
	defer c.hub.mu.RUnlock()
	if c.gone {
		return
	}
	c.sendOut(kind, outFrame{raw: raw})
}

// sendOut is sendRaw for a frame that may be shared with other
// connections (Hub.sharedFrame). Caller MUST hold hub.mu and know that c
// is not gone, as a broadcast over hub.clients does.
func (c *Client) sendOut(kind protocol.Kind, f outFrame) {
	select {
	case c.send <- f:
		metrics.WSFrame(metrics.FrameOut, string(kind))
		metrics.WSSentBytes(string(kind), len(f.raw))
	default:
		c.log.Warn("ws send buffer full, disconnecting client")
		_ = c.conn.Close()
	}
}

func (c *Client) sendError(id, code, message string) {
	c.sendErrorPayload(id, protocol.ErrorPayload{Code: code, Message: message})
}

// sendErrorPayload sends a fully-populated ErrorPayload — used by
// the structured-error paths that need to carry Missing / CardID
// alongside Code + Message (S15 sub-PR 3 insufficient_mana flow).
// Plain code+message callers should keep using sendError for
// brevity; this helper is the escape hatch.
func (c *Client) sendErrorPayload(id string, body protocol.ErrorPayload) {
	payload, err := json.Marshal(body)
	if err != nil {
		c.log.Error("ws marshal error payload", "err", err)
		return
	}
	c.sendFrame(protocol.Frame{
		V:       protocol.Version,
		Kind:    protocol.KindError,
		ID:      id,
		Payload: payload,
	})
}

// A panic closes this socket and no other (ADR 0244); the client dials
// again.
func (c *Client) writePump() {
	contain.Do(c.log, metrics.PanicSocket, c.pumpWrites, "game_id", c.gameID)
}

func (c *Client) pumpWrites() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		_ = c.conn.Close()
	}()

	for {
		select {
		case msg, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			// A feed's newest state goes ahead of a reply queued in
			// send, so the feed's first frame is the socket's first.
			if err := c.writeFeed(); err != nil {
				c.log.Warn("ws write error", "err", err)
				return
			}
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := msg.writeTo(c.conn); err != nil {
				c.log.Warn("ws write error", "err", err)
				return
			}
		case <-c.feedReady:
			if err := c.writeFeed(); err != nil {
				c.log.Warn("ws write error", "err", err)
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// EvictGame closes every connected client bound to gameID, sending a
// WebSocket close frame so the peer knows the game is gone (not a
// transport hiccup) and can render a "game ended" state rather than
// reconnect. Returns the number of clients evicted.
//
// Invoked by the lobby when a game is deleted. The read pump's
// deferred unregister handles the map cleanup when each conn closes,
// so we don't touch h.clients under the write lock here — we just
// close sockets and let the existing lifecycle drain.
func (h *Hub) EvictGame(gameID uuid.UUID) int {
	return h.evictGame(gameID, "game deleted")
}

// TablePanicReason is the close-frame reason EvictAfterPanic sends, with
// code 1000. The client matches on it to say what happened (session.ts).
const TablePanicReason = "table closed after a server error"

// EvictAfterPanic is EvictGame for a table closed after a panic (ADR
// 0244). The close is terminal on the client like a deletion's:
// redialling finds no table until an operator or a restart brings it
// back.
func (h *Hub) EvictAfterPanic(gameID uuid.UUID) int {
	return h.evictGame(gameID, TablePanicReason)
}

func (h *Hub) evictGame(gameID uuid.UUID, reason string) int {
	h.mu.RLock()
	victims := make([]*Client, 0)
	for c := range h.clients {
		if c.gameID == gameID {
			victims = append(victims, c)
		}
	}
	h.mu.RUnlock()

	for _, c := range victims {
		_ = c.conn.WriteControl(
			websocket.CloseMessage,
			websocket.FormatCloseMessage(websocket.CloseNormalClosure, reason),
			time.Now().Add(writeWait),
		)
		_ = c.conn.Close()
	}
	return len(victims)
}

// SeatRemovedReason is the close-frame reason EvictSeat sends, with
// code 1000. The client matches on it to show "you were removed from
// this table" instead of a silent disconnect (#2785), and 1000 is
// terminal on the client (ADR 0044 decision 2): redialling would
// present a session whose seat is gone and be refused.
const SeatRemovedReason = "removed from table"

// EvictSeat closes every player connection bound to (gameID, playerID)
// with close code 1000 and SeatRemovedReason, and returns how many it
// closed. The lobby calls it after the host, the creator or the admin
// removes a seat from a table (#2785, #3093).
//
// Admin connections are left alone: an admin may be bound to the seat
// as a viewer (?player=), that is not the seat holder's session, and
// the admin did not lose anything. Cleanup is the same as EvictGame's:
// close the socket and let the read pump's deferred unregister drain.
func (h *Hub) EvictSeat(gameID, playerID uuid.UUID) int {
	if gameID == uuid.Nil || playerID == uuid.Nil {
		return 0
	}
	h.mu.RLock()
	victims := make([]*Client, 0)
	for c := range h.clients {
		if c.gameID == gameID && c.playerID == playerID && !c.admin {
			victims = append(victims, c)
		}
	}
	h.mu.RUnlock()

	for _, c := range victims {
		_ = c.conn.WriteControl(
			websocket.CloseMessage,
			websocket.FormatCloseMessage(websocket.CloseNormalClosure, SeatRemovedReason),
			time.Now().Add(writeWait),
		)
		_ = c.conn.Close()
	}
	return len(victims)
}

// LiveSpectator is one spectator session with a socket open at a table,
// as the lobby's moderation routes read it (#3113).
type LiveSpectator struct {
	// ID is the session's Principal.SpectatorID.
	ID uuid.UUID
	// Name is the label the spectator gave, or their Discord display
	// name when signed in. "" for a guest who gave none.
	Name string
	// UserID and DiscordID are set for a signed-in spectator. They are
	// what a block holds against; neither is ever sent to a client.
	UserID    uuid.UUID
	DiscordID string
	// Since is when the session's first socket here connected.
	Since time.Time
}

// Spectators lists the spectator sessions with a live socket at gameID,
// oldest first, one entry per session however many tabs it has open. An
// admin's socket is never listed: an admin is not a spectator of the
// table, and cannot be removed from it. A spectator session minted before
// SpectatorID existed has no id and is left out, because nothing could
// address it.
func (h *Hub) Spectators(gameID uuid.UUID) []LiveSpectator {
	if gameID == uuid.Nil {
		return nil
	}
	h.mu.RLock()
	seen := map[uuid.UUID]int{}
	var out []LiveSpectator
	for c := range h.clients {
		if c.gameID != gameID || c.playerID != uuid.Nil || !c.readOnly || c.admin || c.spectatorID == uuid.Nil {
			continue
		}
		if i, ok := seen[c.spectatorID]; ok {
			if c.connectedAt.Before(out[i].Since) {
				out[i].Since = c.connectedAt
			}
			continue
		}
		seen[c.spectatorID] = len(out)
		out = append(out, LiveSpectator{
			ID: c.spectatorID, Name: c.spectatorName,
			UserID: c.userID, DiscordID: c.discordID, Since: c.connectedAt,
		})
	}
	h.mu.RUnlock()
	sort.Slice(out, func(i, j int) bool {
		if !out[i].Since.Equal(out[j].Since) {
			return out[i].Since.Before(out[j].Since)
		}
		return out[i].ID.String() < out[j].ID.String()
	})
	return out
}

// EvictSpectator closes every socket of one spectator session at gameID
// with close code 1000 and SeatRemovedReason, and returns how many it
// closed. The client treats the reason as it does a removed seat's: 1000
// is terminal, and the removed-notice shows. The lobby calls it after the
// host, the creator or an admin removes a spectator (#3113); the session
// itself is refused from then on (auth.WithSeatCheck).
//
// The victims leave h.clients before it returns, not when their read
// pumps notice the close: the lobby answers the removal with
// Spectators straight after, and that list must not still hold the
// session it just removed (#4254). The close frame goes first, so the
// write pump's own empty close (on c.send closing) is never the frame
// the client reads. The read pump's later unregister is a no-op.
func (h *Hub) EvictSpectator(gameID, spectatorID uuid.UUID) int {
	if gameID == uuid.Nil || spectatorID == uuid.Nil {
		return 0
	}
	h.mu.RLock()
	victims := make([]*Client, 0)
	for c := range h.clients {
		if c.gameID == gameID && c.spectatorID == spectatorID && !c.admin {
			victims = append(victims, c)
		}
	}
	h.mu.RUnlock()

	for _, c := range victims {
		_ = c.conn.WriteControl(
			websocket.CloseMessage,
			websocket.FormatCloseMessage(websocket.CloseNormalClosure, SeatRemovedReason),
			time.Now().Add(writeWait),
		)
		h.unregister(c)
		_ = c.conn.Close()
	}
	return len(victims)
}

// SessionRevokedReason is the close-frame reason EvictUserSessions
// sends, with code 1000. 1000 is terminal on the client (ADR 0044
// decision 2), which is right: redialling would present the same
// revoked token and be refused.
const SessionRevokedReason = "session revoked"

// EvictUserSessions closes every connection opened with a session of
// userID issued at or before before — the same rule the authenticator
// applies to a revoked token (ADR 0051 decision 6). The lobby calls it
// after a logout-everywhere or an admin revoke, so a revoked session
// does not keep playing on a socket it opened while it was still good.
// Returns the number of connections closed.
//
// uuid.Nil matches nothing: sessions with no user are not revocable.
// Cleanup is the same as EvictGame's: close the socket and let the read
// pump's deferred unregister drain it.
func (h *Hub) EvictUserSessions(userID uuid.UUID, before time.Time) int {
	if userID == uuid.Nil {
		return 0
	}
	h.mu.RLock()
	victims := make([]*Client, 0)
	for c := range h.clients {
		if c.userID == userID && !c.issuedAt.After(before) {
			victims = append(victims, c)
		}
	}
	h.mu.RUnlock()

	for _, c := range victims {
		_ = c.conn.WriteControl(
			websocket.CloseMessage,
			websocket.FormatCloseMessage(websocket.CloseNormalClosure, SessionRevokedReason),
			time.Now().Add(writeWait),
		)
		_ = c.conn.Close()
	}
	return len(victims)
}

// AdminModeChangedCode and AdminModeChangedReason are the close frame
// RebindUserSessions sends (ADR 0112 §2 item 5). 4001 is in the range
// RFC 6455 leaves to applications, and any code other than 1000 is
// non-terminal on the client: it asks GET /me, then reconnects, and the
// upgrade runs again with the new answer.
const (
	AdminModeChangedCode   = 4001
	AdminModeChangedReason = "admin mode changed"
)

// RebindUserSessions closes every connection of userID whose admin bit
// differs from admin, with close code 4001, and returns how many it
// closed. The lobby calls it when the person switches admin mode, and
// the sweeper when admin mode lapses.
//
// The bit is never flipped on a live connection. A seatless admin
// binding is writable, so flipping it to false in place would leave a
// seatless, writable, non-admin socket whose caller (uuid.Nil) the
// engine reads as "bypass the seat checks": that would fail open.
// Closing it makes the client dial again, and AuthorizeUpgrade decides
// the new binding from scratch. uuid.Nil (no user) closes nothing.
func (h *Hub) RebindUserSessions(userID uuid.UUID, admin bool) int {
	if userID == uuid.Nil {
		return 0
	}
	h.mu.RLock()
	victims := make([]*Client, 0)
	for c := range h.clients {
		if c.userID == userID && c.admin != admin {
			victims = append(victims, c)
		}
	}
	h.mu.RUnlock()

	for _, c := range victims {
		_ = c.conn.WriteControl(
			websocket.CloseMessage,
			websocket.FormatCloseMessage(AdminModeChangedCode, AdminModeChangedReason),
			time.Now().Add(writeWait),
		)
		_ = c.conn.Close()
	}
	return len(victims)
}

// closeGracePeriod bounds how long Shutdown waits, per client, after a
// successful close-frame write before it forces the connection shut.
//
// #518: WriteControl returning nil only means the kernel accepted the
// close frame's bytes — it says nothing about whether they reached the
// peer before the FIN (or RST) that an immediately following Close()
// sends on the same socket. Racing those two is exactly what let a
// client observe 1001 on one deploy and 1006 (abnormal closure) on the
// next of the same binary. Waiting here — for the peer's own close
// response to land (which unblocks readPump and closes the connection
// first, making our own Close a no-op) or for closeGracePeriod to
// elapse, whichever is sooner — gives the write time to actually leave
// the process before we would otherwise sever it ourselves.
const closeGracePeriod = 250 * time.Millisecond

// Shutdown marks the hub as closed (so new registrations are rejected),
// closes every connected client, and waits for their read/write pumps
// to exit, or ctx to cancel — whichever comes first. With zero clients,
// this returns essentially immediately. Safe to call once.
//
// Each client is closed on its own goroutine so one slow write (or one
// client waiting out its closeGracePeriod) cannot delay the rest; ctx
// still bounds the whole operation, both here and in the final wait on
// h.wg below.
func (h *Hub) Shutdown(ctx context.Context) {
	h.mu.Lock()
	h.closed = true
	clients := make([]*Client, 0, len(h.clients))
	for c := range h.clients {
		clients = append(clients, c)
	}
	h.mu.Unlock()

	var wg sync.WaitGroup
	for _, c := range clients {
		if ctx.Err() != nil {
			break
		}
		c := c
		wg.Add(1)
		go func() {
			defer wg.Done()
			h.closeAndDrop(ctx, c)
		}()
	}
	wg.Wait()

	done := make(chan struct{})
	go func() {
		h.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-ctx.Done():
	}
}

// closeAndDrop sends c the shutdown close frame and only then drops the
// connection. If the write itself fails, the peer is already gone (or
// the pipe is broken) and there is nothing left to flush, so it closes
// immediately. Otherwise it gives the write closeGracePeriod — or less,
// if ctx is shorter — to actually reach the peer before Close tears the
// socket down. c's own readPump typically wins this race in practice
// (the peer's close response, or its read erroring out, makes readPump
// call Close first), and Close is safe to call more than once.
func (h *Hub) closeAndDrop(ctx context.Context, c *Client) {
	err := c.conn.WriteControl(
		websocket.CloseMessage,
		websocket.FormatCloseMessage(websocket.CloseGoingAway, "server shutting down"),
		time.Now().Add(writeWait),
	)
	if err == nil {
		timer := time.NewTimer(closeGracePeriod)
		defer timer.Stop()
		select {
		case <-timer.C:
		case <-ctx.Done():
		}
	}
	_ = c.conn.Close()
}
