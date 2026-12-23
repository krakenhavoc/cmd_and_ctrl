package ws

// panic.go contains a panic to the table it happened on (ADR 0244,
// #7507).
//
// Every Room method that runs engine or projection code under r.mu
// defers containLocked. When one panics:
//
//   - a commit that took a pre-commit clone is rolled back to it: the
//     table is exactly where its players last saw it, and the caller
//     gets ErrTablePanicked;
//   - a read changed nothing, so the caller gets ErrTablePanicked and
//     the table goes on;
//   - anything else (a bot's commit, which takes no clone under ADR
//     0194, an undo, or a rollback that panics itself) leaves a state
//     nobody can vouch for, so the table is CLOSED;
//   - and so is a table on its MaxTablePanics-th panic, whatever kind,
//     so one that panics on every wake cannot spin for ever.
//
// A closed table is out of the room manager and the lobby, but nothing
// of it on disk is removed or written: its restore point is the last one
// it wrote, and the next boot (or an admin's hot restore) brings it back
// from there. Until then every method answers ErrTableClosedByPanic.

import (
	"log/slog"
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/contain"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/metrics"
)

// MaxTablePanics is how many panics a table survives being rolled back
// from, less one: it is closed on this one.
const MaxTablePanics = 3

// ErrTablePanicked is returned by a room method whose work panicked and
// was undone. The table is as it was before the call.
var ErrTablePanicked = errSentinel("ws: the server hit an error; nothing at the table changed")

// ErrTableClosedByPanic is returned by every method of a room that was
// closed after a panic.
var ErrTableClosedByPanic = errSentinel("ws: the table was closed after a server error")

// rollbackPoint is a room as it was when a commit began.
type rollbackPoint struct {
	// pre is the pre-commit clone, nil when the commit took none.
	pre  *game.Game
	undo []undoEntry
	seq  uint64
	// read marks a call that mutates nothing, so there is nothing to
	// put back.
	read bool
}

// markLocked is the rollback point of the commit starting now. A commit
// that takes a clone sets pre to it. The undo ring is copied because
// pushing onto it edits older entries in place. Caller MUST hold r.mu.
func (r *Room) markLocked() rollbackPoint {
	return rollbackPoint{undo: slices.Clone(r.undoStack), seq: r.seq}
}

// ID is the ID of the room's game. Safe from any goroutine, as Game.ID is
// not: an undo writes that one.
func (r *Room) ID() uuid.UUID { return r.id }

// ClosedByPanic reports whether the table was closed after a panic. Its
// Game may be half way through a mutation: nothing may record, show or
// persist what it says. Safe from any goroutine.
func (r *Room) ClosedByPanic() bool { return r.closedByPanic.Load() }

// containLocked is deferred by every guarded room method, straight after
// r.mu is taken, so that it runs before the unlock. It recovers a panic,
// logs and counts it, puts the table back or closes it, and sets *err.
// With containment off (contain.Enabled) the panic goes on.
//
// It calls recover, so it must be the deferred func itself. Caller MUST
// hold r.mu.
func (r *Room) containLocked(where string, back *rollbackPoint, err *error) {
	if !contain.Enabled() {
		return
	}
	p := recover()
	if p == nil {
		return
	}
	contain.Report(r.log, where, p, "game_id", r.id, "seq", r.seq, "table_panics", r.panics+1)
	r.staged = nil
	r.panics++
	switch {
	case !back.read && (back.pre == nil || !r.rollbackAfterPanicLocked(back)):
		r.closeAfterPanicLocked("the panic left the game half way through a change that cannot be undone")
	case r.panics >= MaxTablePanics:
		r.closeAfterPanicLocked("the table panicked too many times")
	default:
		*err = ErrTablePanicked
		return
	}
	*err = ErrTableClosedByPanic
}

// rollbackAfterPanicLocked puts the room back to where the commit began
// and reports whether it could.
//
// A commit may have captured frames of its own on the way (an automatic
// answer is captured before the next is given), each with a seq, a
// replay line and a dump. Nobody was sent them. The room captures once
// more in that case, as an undo does, so the newest line, dump and
// restore point are the state the table is really in. Caller MUST hold
// r.mu.
func (r *Room) rollbackAfterPanicLocked(back *rollbackPoint) (ok bool) {
	defer func() {
		if p := recover(); p != nil {
			contain.Report(r.log, metrics.PanicRollback, p, "game_id", r.id, "seq", r.seq)
			r.staged = nil
			ok = false
		}
	}()
	r.Game.WithWriteLock(func() { r.Game.RestoreAfterPanic(back.pre) })
	r.undoStack = back.undo
	r.pendingAnnotation = nil
	// Caches the panic may have left half written.
	r.rawViewGame = nil
	r.eventLog = game.EncodedEventLog{}
	if r.seq == back.seq {
		return true
	}
	_, _, err := r.captureLocked(true)
	return err == nil
}

// closeAfterPanicLocked closes the table (the file comment). The restore
// gate shuts first, so neither a pending capture nor its timer writes
// the file again. Leaving the manager and the lobby takes their locks,
// which the caller may already hold, and stopping the table's bots waits
// for the very goroutine that may be calling, so both happen on a
// goroutine of their own. Caller MUST hold r.mu.
func (r *Room) closeAfterPanicLocked(why string) {
	if !r.closedByPanic.CompareAndSwap(false, true) {
		return
	}
	r.closeRestorePoints()
	r.restorePending = nil
	r.stopRestoreTimerLocked()
	r.undoStack = nil
	metrics.TableClosedByPanic()
	r.log.Error("table closed after a panic; its files are kept, and a restart or POST /admin/capacity/restore-deferred brings it back from its last restore point",
		"game_id", r.id, "why", why, "seq", r.seq,
		"restore_point_seq", r.lastRestorePoint.Seq, "has_restore_point", !r.lastRestorePoint.At.IsZero())
	// Whoever waits on the room finds it closed.
	r.notify()
	if leave := r.onPanicClose; leave != nil {
		go contain.Do(r.log, metrics.PanicLobby, func() { leave(r) }, "game_id", r.id)
	}
}

// NotePanic counts a panic a caller recovered while working on this
// table outside the room's lock (a bot runner, a lobby sweep, a socket)
// and reports whether the table is closed, now or already. The caller
// has logged it. Safe from any goroutine that does not hold the room.
func (r *Room) NotePanic() (closed bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.panics++
	if r.panics >= MaxTablePanics {
		r.closeAfterPanicLocked("the table panicked too many times")
	}
	return r.ClosedByPanic()
}

// CloseAfterPanic closes the table at once, for a caller whose own panic
// left the table unusable.
func (r *Room) CloseAfterPanic(why string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.closeAfterPanicLocked(why)
}

// SetPanicCloseHandler sets what runs when a table is closed after a
// panic, once it has left the manager: the lobby drops its entry, stops
// its bots and closes its sockets. It runs on its own goroutine, holding
// nothing. The lobby sets it when it is built.
func (m *RoomManager) SetPanicCloseHandler(fn func(id uuid.UUID, r *Room)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.onPanicClose = fn
}

// dropAfterPanic takes a closed room out of the registry. Unlike Delete
// and Unload it touches no file.
func (m *RoomManager) dropAfterPanic(r *Room) {
	id := r.id
	m.mu.Lock()
	if m.rooms[id] == r {
		delete(m.rooms, id)
	}
	fn := m.onPanicClose
	m.mu.Unlock()
	if fn != nil {
		fn(id, r)
	}
}

// containRestore runs one restore point's turn of a restore pass, with
// the table marked busy for a crash no recover can see. A panic becomes
// an ordinary failed outcome: the file stays, and the pass goes on.
func (m *RoomManager) containRestore(id uuid.UUID, path string, fn func() RestoreOutcome) (out RestoreOutcome) {
	defer markBusy(m.dumpDir, id)()
	defer func() {
		if !contain.Enabled() {
			return
		}
		if p := recover(); p != nil {
			contain.Report(m.log, metrics.PanicBoot, p, "game_id", id, "path", path)
			m.log.Error("restore point panicked the restore; game abandoned (file kept)", "game_id", id, "path", path)
			out = RestoreOutcome{GameID: id, Err: errRestorePanicked, Reason: ReasonPanic}
		}
	}()
	return fn()
}

// errRestorePanicked is the Err of a ReasonPanic outcome.
var errRestorePanicked = errSentinel("ws: restoring the game panicked")

// Contain runs one turn of a lobby goroutine's work on this table, and
// reports whether it panicked and whether the table is closed for it.
func (r *Room) Contain(log *slog.Logger, where string, fn func()) (panicked, closed bool) {
	if !contain.Do(log, where, fn, "game_id", r.id) {
		return false, false
	}
	return true, r.NotePanic()
}
