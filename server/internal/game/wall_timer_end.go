package game

// wall_timer_end.go — seam S8-20 (#6479, owner answer Q11 (a)): a trigger
// when a real-time timer runs out.
//
// S7-27 (wall_clock.go) gave the table its own clock and cards their
// timers, read only when a card's own clause asked. A timer that ends
// while nobody acts needs someone to notice: the lobby's away tick, which
// already looks at every live table every AwayTickEvery and holds the
// clock while a seat is gone, asks WallTimersDue and, when one has run its
// length, calls FireEndedWallTimers through the room. That emits one
// EventWallTimerEnded per ended timer, marks it Fired so it is announced
// once, and runs the state-based actions and the CR 603.3 drain, so a
// "when it runs out" trigger goes on the stack at once. A trigger put on
// the stack restarts the pass succession (CR 117.4: the players have not
// passed over it).
//
// The tick is coarse (seconds), so a timer is noticed up to one tick after
// it ends; the table clock it reads is exact, and it stands still while
// the table is paused or a seat is disconnected (S7-27).
//
// Everything here is data: the timer's Fired bit, an event, and the
// existing event-conditioned delayed triggers (DelayedTrigger.On) for "when
// it runs out". No route from Game to a func.

import (
	"time"

	"github.com/google/uuid"
)

// WallTimersDue reports whether a timer has run its length and not yet
// been announced: the lobby's cheap question before it takes the write
// lock. Takes the read lock.
func (g *Game) WallTimersDue() bool {
	g.mu.RLock()
	defer g.mu.RUnlock()
	if g.State != StateActive {
		return false
	}
	now := g.wallClock.elapsedMS(wallNow())
	for _, t := range g.WallTimers {
		if !t.Fired && now-t.StartMS >= t.LengthMS {
			return true
		}
	}
	return false
}

// FireEndedWallTimers announces every timer that has run its length and
// not been announced yet, in the order they were started: each is marked
// Fired and EventWallTimerEnded is emitted for it, then the state-based
// actions and the trigger drain run (CR 603.3), so the triggers they
// started are on the stack. Reports whether any timer ended. Takes the
// write lock; called by the lobby through the room, never by a player.
func (g *Game) FireEndedWallTimers() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.fireEndedWallTimersLocked(wallNow())
}

func (g *Game) fireEndedWallTimersLocked(now time.Time) bool {
	if g.State != StateActive {
		return false
	}
	at := g.wallClock.elapsedMS(now)
	var ended []WallTimer
	for i := range g.WallTimers {
		t := &g.WallTimers[i]
		if t.Fired || at-t.StartMS < t.LengthMS {
			continue
		}
		t.Fired = true
		ended = append(ended, *t)
	}
	if len(ended) == 0 {
		return false
	}
	stack := g.stackSizeLocked()
	for _, t := range ended {
		g.EmitEvent(Event{
			Kind:   EventWallTimerEnded,
			CardID: t.Source,
			Actor:  t.Controller,
			Source: t.ID,
		})
	}
	// S9-09: a timed prompt whose time ran out is answered as time
	// running out, and its timer goes with it.
	for _, t := range ended {
		if t.Prompt != uuid.Nil {
			g.timeOutPromptLocked(t.Prompt)
			g.StopWallTimerForEffect(t.ID)
		}
	}
	g.runStateChecksLocked()
	if g.stackSizeLocked() != stack {
		g.restartPassSuccessionLocked()
	}
	return true
}

// stackSizeLocked is how many items (spells and abilities) are on the
// stack.
func (g *Game) stackSizeLocked() int { return len(g.StackMeta) }

// WallTimerRunningLocked reports whether `player` has a timer that has
// not yet run its length ("if you don't have a timer running", Noyd).
//
// Caller must hold g.mu (read or write).
func (g *Game) WallTimerRunningLocked(player uuid.UUID) bool {
	at := g.wallClock.elapsedMS(wallNow())
	for _, t := range g.WallTimers {
		if t.Controller == player && !t.Fired && at-t.StartMS < t.LengthMS {
			return true
		}
	}
	return false
}

// WallTimerStatus is one timer as the table is shown it (S8-20): whose it
// is, the card that started it, its length, how much is left now, and
// whether it is counting down (false once it has ended and while the
// table clock is held).
type WallTimerStatus struct {
	ID          uuid.UUID
	Controller  uuid.UUID
	SourceName  string
	LengthMS    int64
	RemainingMS int64
	Running     bool
	// Prompt is the pending choice the timer bounds (S9-09), uuid.Nil
	// for a card's own timer.
	Prompt uuid.UUID
}

// WallTimersForLocked lists `player`'s timers in the order they started.
//
// Caller must hold g.mu (read or write).
func (g *Game) WallTimersForLocked(player uuid.UUID) []WallTimerStatus {
	var out []WallTimerStatus
	at := g.wallClock.elapsedMS(wallNow())
	for _, t := range g.WallTimers {
		if t.Controller != player {
			continue
		}
		left := t.LengthMS - (at - t.StartMS)
		if left < 0 {
			left = 0
		}
		out = append(out, WallTimerStatus{
			ID:          t.ID,
			Controller:  t.Controller,
			SourceName:  t.SourceName,
			LengthMS:    t.LengthMS,
			RemainingMS: left,
			Running:     left > 0 && !g.wallClock.held,
			Prompt:      t.Prompt,
		})
	}
	return out
}
