package ws

import (
	"log/slog"
	"os"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/replayfile"
)

// RoomManager is the keyed registry of active Rooms, one per active
// game. Replaces the S03 single-room singleton and is the boundary the
// hub consults on WebSocket upgrade to find the room a client is
// asking for (via /ws?game=<uuid>).
//
// At S04 rooms live for as long as the process does; Delete is exposed
// for future use but not wired into the lobby yet — if the server
// restarts, in-memory games are lost and clients get a "game not
// found" on reconnect. Persistence across restarts is deferred.
//
// Safe for concurrent use.
type RoomManager struct {
	mu      sync.RWMutex
	rooms   map[uuid.UUID]*Room
	log     *slog.Logger
	dumpDir string
	// restoreEvery is the restore-point interval given to every room
	// Create makes and every room the restore pass rebuilds (#3823,
	// restore_rate.go). Zero, the default, writes on every restorable
	// commit; the server sets CMDCTRL_RESTORE_POINT_INTERVAL's value.
	restoreEvery time.Duration
	// boot is the armed boot measurement the next restore pass takes
	// (deploy_cost.go, #3037); nil when none is armed.
	boot *bootMeasurement
	// planechaseOffered is whether this deployment offers the
	// Planechase table option (ADR 0216, owner answer 3), from
	// appenv.Features.Planechase. The lobby's settings door and the
	// hub's set_table_settings both read it, so one switch gates every
	// way of turning the option on. Off by default: a forgotten call
	// fails closed.
	planechaseOffered bool
	// replayMu is held while a replay file is replaced or removed, so the
	// compression sweep (replay_compress.go), an account deletion's scrub
	// and a table's deletion never cross. Taken after a room's mu.
	replayMu sync.Mutex

	// onPanicClose is the lobby's half of closing a table after a panic
	// (panic.go), and crashes the crash record the boot read, with the
	// tables it quarantines (crash_record.go). Both guarded by mu.
	onPanicClose func(id uuid.UUID, r *Room)
	crashes      crashRecord
	// onReopen is what the lobby does when an ended game is back in play
	// (reopen.go). Guarded by mu.
	onReopen func(id uuid.UUID, r *Room)
}

// SetPlanechaseOffered sets whether tables may turn Planechase on. The
// server calls it once, at boot, from appenv.Features.Planechase.
func (m *RoomManager) SetPlanechaseOffered(on bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.planechaseOffered = on
}

// PlanechaseOffered reports whether tables may turn Planechase on. A
// nil manager offers nothing.
func (m *RoomManager) PlanechaseOffered() bool {
	if m == nil {
		return false
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.planechaseOffered
}

// SetRestorePointInterval sets the restore-point interval for rooms
// this manager creates or restores from now on (#3823). Zero or less
// writes on every restorable commit. The server calls it once, at
// boot, before the restore pass.
func (m *RoomManager) SetRestorePointInterval(d time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.restoreEvery = max(d, 0)
}

// restorePointInterval reads the interval under the manager's lock.
func (m *RoomManager) restorePointInterval() time.Duration {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.restoreEvery
}

// NewRoomManager constructs an empty RoomManager. dumpDir is the root
// passed to every Room created via Create; empty string disables
// crash-recovery writes for all rooms uniformly.
func NewRoomManager(log *slog.Logger, dumpDir string) *RoomManager {
	if log == nil {
		log = slog.Default()
	}
	return &RoomManager{
		rooms:   make(map[uuid.UUID]*Room),
		log:     log,
		dumpDir: dumpDir,
	}
}

// Create wraps the given game in a Room, registers it keyed by the
// game's ID, and returns the Room. If a room with the same game ID is
// already registered, the existing room is returned and no new Room is
// constructed — callers should treat the returned *Room as the
// canonical one.
func (m *RoomManager) Create(g *game.Game) *Room {
	m.mu.Lock()
	defer m.mu.Unlock()
	if existing, ok := m.rooms[g.ID]; ok {
		return existing
	}
	r := NewRoom(g, m.log, m.dumpDir)
	r.restoreEvery = m.restoreEvery
	r.onPanicClose = m.dropAfterPanic
	r.onReopen = m.reopened
	m.rooms[g.ID] = r
	return r
}

// CreateEphemeral is Create for a room that writes nothing to disk:
// no crash dump, no replay log and, above all, no restore point, so a
// restart never brings it back. It is the tutorial's practice table
// (ADR 0076 §2.2): there is no resume, so a restore point would only
// rebuild a table nobody is coming back to, with a bot runner
// relaunched to play it. Like Create, an existing room with the same
// game ID is returned unchanged.
func (m *RoomManager) CreateEphemeral(g *game.Game) *Room {
	m.mu.Lock()
	defer m.mu.Unlock()
	if existing, ok := m.rooms[g.ID]; ok {
		return existing
	}
	r := NewRoom(g, m.log, "")
	r.onPanicClose = m.dropAfterPanic
	r.onReopen = m.reopened
	m.rooms[g.ID] = r
	return r
}

// Register inserts a pre-constructed Room into the manager. Used by
// tests and by any caller that needs a non-default Room configuration.
// Overwrites any existing room with the same game ID.
func (m *RoomManager) Register(r *Room) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r.onPanicClose = m.dropAfterPanic
	r.onReopen = m.reopened
	m.rooms[r.Game.ID] = r
}

// Get returns the room for the given game ID, or nil if none is
// registered. A nil return is the manager's way of saying "unknown
// game" — callers should convert this into a wire-level error.
func (m *RoomManager) Get(id uuid.UUID) *Room {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.rooms[id]
}

// List returns a snapshot of all registered rooms, sorted by creation
// time of their underlying game (oldest first). The returned slice is
// safe to iterate without holding the manager's lock.
func (m *RoomManager) List() []*Room {
	m.mu.RLock()
	out := make([]*Room, 0, len(m.rooms))
	for _, r := range m.rooms {
		out = append(out, r)
	}
	m.mu.RUnlock()
	sort.Slice(out, func(i, j int) bool {
		return out[i].Game.CreatedAt.Before(out[j].Game.CreatedAt)
	})
	return out
}

// Delete removes a room from the manager and best-effort removes its
// on-disk artifacts (the crash-recovery snapshot and the replay log
// — without this, deleted games' files accumulate forever). Removal
// failures are logged, never fatal: the in-memory delete is the
// operation that matters. Does not close the room's underlying game
// or notify connected clients — the hub is responsible for evicting
// clients bound to the deleted game separately.
func (m *RoomManager) Delete(id uuid.UUID) {
	m.mu.Lock()
	r := m.rooms[id]
	delete(m.rooms, id)
	dumpDir := m.dumpDir
	m.mu.Unlock()

	// Before the files go: a pending restore point, or its trailing
	// timer, must not write the file back after the reaper (#3823).
	if r != nil {
		r.closeRestorePoints()
	}

	if dumpDir == "" {
		return
	}
	m.forgetCrashes(id)
	// snapshotPath / replayPath (room.go) are the same helpers the
	// writers use, so the reaper can't drift from the layout.
	for _, path := range []string{
		snapshotPath(dumpDir, id),
		// A deleted game must not be rebuilt by the next boot.
		restorePointPath(dumpDir, id),
	} {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			m.log.Warn("delete game artifact failed", "path", path, "err", err)
		}
	}
	m.replayMu.Lock()
	defer m.replayMu.Unlock()
	if err := replayfile.Remove(replayPath(dumpDir, id)); err != nil {
		m.log.Warn("delete game artifact failed", "path", replayPath(dumpDir, id), "err", err)
	}
}

// Unload is Delete that keeps the replay (ADR 0211 §4): the room leaves
// memory, its pending restore point is cancelled, and its restore point
// and crash snapshot are removed, so no boot brings it back, but the
// replay log stays for whoever opens the table's history. The lobby
// unloads an idle-closed table this way once its keep window ends.
func (m *RoomManager) Unload(id uuid.UUID) {
	m.mu.Lock()
	r := m.rooms[id]
	delete(m.rooms, id)
	dumpDir := m.dumpDir
	m.mu.Unlock()

	if r != nil {
		r.closeRestorePoints()
	}
	if dumpDir == "" {
		return
	}
	m.forgetCrashes(id)
	for _, path := range []string{
		snapshotPath(dumpDir, id),
		restorePointPath(dumpDir, id),
	} {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			m.log.Warn("unload game artifact failed", "path", path, "err", err)
		}
	}
}

// Release takes a room out of memory and leaves everything it has on
// disk, so a later restore pass brings the table back. Unlike Delete and
// Unload it removes nothing: it is for a table that was rebuilt but that
// the lobby could not take in just now. The room writes no restore point
// from here on.
func (m *RoomManager) Release(id uuid.UUID) {
	m.mu.Lock()
	r := m.rooms[id]
	delete(m.rooms, id)
	m.mu.Unlock()
	if r != nil {
		r.closeRestorePoints()
	}
}

// DumpDir returns the data root this manager writes artifacts under,
// or "" when disk persistence is disabled. Exposed so the lobby can
// store its own metadata beside the engine snapshots without a second
// configuration knob that could disagree with this one.
func (m *RoomManager) DumpDir() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.dumpDir
}

// Count returns the number of registered rooms.
func (m *RoomManager) Count() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.rooms)
}

// Singleton returns the sole registered room if exactly one exists,
// otherwise nil. Used by ServeWS as a backward-compat convenience so
// pre-S04 tests that dial /ws with no game query param still hit the
// one-and-only room. Multi-game deployments always pass ?game=...
// explicitly, so this is never reached in production.
func (m *RoomManager) Singleton() *Room {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if len(m.rooms) != 1 {
		return nil
	}
	for _, r := range m.rooms {
		return r
	}
	return nil
}
