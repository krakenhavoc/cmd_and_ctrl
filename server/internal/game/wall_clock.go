package game

// wall_clock.go: seam S7-27, wall-clock time (#6479, owner answer Q11 (a)).
//
// A handful of Un and playtest cards measure real time: "start a
// 30-minute timer", "in the next ten seconds". The owner decided they
// read the SERVER's clock, and that the clock stands still while the
// table is paused or a seat is disconnected. So a game keeps its own
// running time, not the time of day:
//
//   - The table clock (Game.wallClock) is the wall time the game has
//     spent running. It runs from NewGame, stands still while held
//     (SetWallClockHeld: the lobby holds it while a seated, living
//     player has no connection, and while the game is not active), and
//     does not exist while the server is down or the game is not
//     loaded, which is the other way a table is paused. It only ever
//     climbs while the game is in memory: an undo does not give real
//     time back (RestoreFrom keeps the live clock, as it keeps the
//     settings).
//   - A timer (Game.WallTimers) is data: who started it, from which
//     card, how long it lasts, and the table-clock reading when it
//     started. A card asks how much is left or whether it has ended.
//     Undo takes a timer the undone action started away with it.
//   - The snapshot carries no clock at all, only each timer's running
//     time so far (wallTimerSnapshot.RanMS). A restore starts a fresh
//     clock and rebases each timer on it, so a timer survives a restart
//     with exactly the running time it had when the snapshot was taken,
//     and the hours the server was down do not count.
//
// Everything here is plain data. The clock's time source is a package
// variable, not a field, so no route from Game reaches a func
// (closure_fields.txt is untouched).

import (
	"time"

	"github.com/google/uuid"
)

// wallNow is the time source of every table clock. Tests replace it with
// SetWallClockNowForTest.
var wallNow = time.Now

// SetWallClockNowForTest replaces the table clocks' time source and
// returns the function that puts the previous one back. Never called by
// production code. Not safe while another goroutine drives a game.
func SetWallClockNowForTest(now func() time.Time) (restore func()) {
	prev := wallNow
	wallNow = now
	return func() { wallNow = prev }
}

// wallClock is one game's running time. bankedMS is the running time of
// every finished stretch; since is when the current stretch began, the
// zero time while the clock is held.
type wallClock struct {
	bankedMS int64
	since    time.Time
	held     bool
}

// startWallClock begins a running stretch at now: a new game, or one just
// restored from a snapshot.
func startWallClock(now time.Time) wallClock {
	return wallClock{since: now}
}

// elapsedMS is the running time at now, in milliseconds.
func (c wallClock) elapsedMS(now time.Time) int64 {
	if c.held || c.since.IsZero() {
		return c.bankedMS
	}
	d := now.Sub(c.since).Milliseconds()
	if d < 0 {
		d = 0
	}
	return c.bankedMS + d
}

// WallTimer is one real-time timer a card started (S7-27). StartMS is the
// table clock's reading when it started; it can be negative after a
// restore, which rebases the timer on a fresh clock.
type WallTimer struct {
	ID         uuid.UUID
	Controller uuid.UUID
	Source     uuid.UUID
	LengthMS   int64
	StartMS    int64
	// Fired says the timer has ended and its EventWallTimerEnded was
	// emitted (S8-20), so it is announced once.
	Fired bool
	// SourceName is the source card's name as the timer started, which
	// the table is shown beside the countdown (S8-20). Read once, while
	// the card was public, so a later move to a hidden zone leaks
	// nothing.
	SourceName string
	// Prompt is the pending choice this timer bounds (S9-09, a timed
	// prompt: "you have ten seconds to ..."), uuid.Nil for a card's own
	// timer. When it runs out the prompt is answered as time running out
	// (timed_prompt.go), and it goes when the prompt does.
	Prompt uuid.UUID
}

// wallTimerSnapshot is a WallTimer on disk: its running time so far in
// place of its start, so it does not depend on a clock the file cannot
// carry.
type wallTimerSnapshot struct {
	ID         uuid.UUID `json:"id"`
	Controller uuid.UUID `json:"controller,omitempty"`
	Source     uuid.UUID `json:"source,omitempty"`
	LengthMS   int64     `json:"lengthMs"`
	RanMS      int64     `json:"ranMs,omitempty"`
	// Fired is WallTimer.Fired (S8-20). Absent from every earlier file.
	Fired bool `json:"fired,omitempty"`
	// SourceName is WallTimer.SourceName (S8-20). Absent from every
	// earlier file, which shows the timer unnamed.
	SourceName string `json:"sourceName,omitempty"`
	// Prompt is WallTimer.Prompt (S9-09). Absent from every earlier file
	// and from a card's own timer.
	Prompt uuid.UUID `json:"prompt,omitempty"`
}

// SetWallClockHeld holds (true) or releases (false) the table clock. The
// lobby calls it on every away tick: held while a seated player who is
// still in the game has no connection, or the game is not active. A
// call that changes nothing is a no-op. Takes the write lock.
func (g *Game) SetWallClockHeld(held bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.setWallClockHeldLocked(held, wallNow())
}

func (g *Game) setWallClockHeldLocked(held bool, now time.Time) {
	if g.wallClock.held == held {
		return
	}
	if held {
		g.wallClock.bankedMS = g.wallClock.elapsedMS(now)
		g.wallClock.since = time.Time{}
	} else {
		g.wallClock.since = now
	}
	g.wallClock.held = held
}

// WallClockHeld reports whether the table clock is standing still.
func (g *Game) WallClockHeld() bool {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.wallClock.held
}

// WallClockElapsed is the table clock: the wall time this game has spent
// running since it was created or last restored. Takes the read lock.
func (g *Game) WallClockElapsed() time.Duration {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return time.Duration(g.wallClock.elapsedMS(wallNow())) * time.Millisecond
}

// StartWallTimerForEffect starts a timer of length for controller, from
// the card source, and returns its ID. A length under a millisecond is
// refused with ErrInvalidParam.
//
// Caller must hold g.mu in write mode.
func (g *Game) StartWallTimerForEffect(controller, source uuid.UUID, length time.Duration) (uuid.UUID, error) {
	if length < time.Millisecond {
		return uuid.Nil, ErrInvalidParam
	}
	t := WallTimer{
		ID:         uuid.New(),
		Controller: controller,
		Source:     source,
		LengthMS:   length.Milliseconds(),
		StartMS:    g.wallClock.elapsedMS(wallNow()),
	}
	// S8-20: the name the table is shown, read while the card is public.
	if z := g.findCardZoneLocked(source); z != nil && (z.Kind == ZoneBattlefield || z.Kind == ZoneStack || z.Kind == ZoneGraveyard) {
		if c, ok := g.LookupCardForEffect(source); ok && !c.FaceDown {
			t.SourceName = c.Name
		}
	}
	g.WallTimers = append(g.WallTimers, t)
	return t.ID, nil
}

// StopWallTimerForEffect removes a timer. An unknown ID is not an error.
//
// Caller must hold g.mu in write mode.
func (g *Game) StopWallTimerForEffect(id uuid.UUID) {
	for i := range g.WallTimers {
		if g.WallTimers[i].ID == id {
			g.WallTimers = append(g.WallTimers[:i:i], g.WallTimers[i+1:]...)
			return
		}
	}
}

// WallTimerRemainingLocked is how much of timer id's length is left, 0 once
// it has ended. ok is false for a timer that does not exist (never
// started, stopped, or undone).
//
// Caller must hold g.mu (read or write).
func (g *Game) WallTimerRemainingLocked(id uuid.UUID) (left time.Duration, ok bool) {
	now := g.wallClock.elapsedMS(wallNow())
	for _, t := range g.WallTimers {
		if t.ID != id {
			continue
		}
		rest := t.LengthMS - (now - t.StartMS)
		if rest < 0 {
			rest = 0
		}
		return time.Duration(rest) * time.Millisecond, true
	}
	return 0, false
}

// WallTimerEndedLocked reports whether timer id exists and has run its
// full length.
//
// Caller must hold g.mu (read or write).
func (g *Game) WallTimerEndedLocked(id uuid.UUID) bool {
	left, ok := g.WallTimerRemainingLocked(id)
	return ok && left == 0
}

// WallTimerRemaining is WallTimerRemainingLocked under the read lock.
func (g *Game) WallTimerRemaining(id uuid.UUID) (time.Duration, bool) {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.WallTimerRemainingLocked(id)
}

func cloneWallTimers(in []WallTimer) []WallTimer {
	if len(in) == 0 {
		return nil
	}
	return append([]WallTimer(nil), in...)
}

// snapshotWallTimers writes each timer's running time at now.
func snapshotWallTimers(c wallClock, in []WallTimer, now time.Time) []wallTimerSnapshot {
	if len(in) == 0 {
		return nil
	}
	at := c.elapsedMS(now)
	out := make([]wallTimerSnapshot, len(in))
	for i, t := range in {
		ran := at - t.StartMS
		if ran < 0 {
			ran = 0
		}
		out[i] = wallTimerSnapshot{ID: t.ID, Controller: t.Controller, Source: t.Source, LengthMS: t.LengthMS, RanMS: ran, Fired: t.Fired, SourceName: t.SourceName, Prompt: t.Prompt}
	}
	return out
}

// restoreWallTimers rebases each timer on c, a clock that has just
// started, so each has run exactly what the file says.
func restoreWallTimers(c wallClock, in []wallTimerSnapshot, now time.Time) []WallTimer {
	if len(in) == 0 {
		return nil
	}
	at := c.elapsedMS(now)
	out := make([]WallTimer, len(in))
	for i, t := range in {
		out[i] = WallTimer{ID: t.ID, Controller: t.Controller, Source: t.Source, LengthMS: t.LengthMS, StartMS: at - t.RanMS, Fired: t.Fired, SourceName: t.SourceName, Prompt: t.Prompt}
	}
	return out
}
