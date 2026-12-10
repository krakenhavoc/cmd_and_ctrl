package lobby

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// S7-27, owner answer Q11 (a): the away tick holds the table clock while
// a seated player has no connection, and releases it when they are back.
// A hidden tab is not a disconnection.
func TestTheAwayTickHoldsTheTableClockWhileASeatIsOffline(t *testing.T) {
	s := newAwayStack(t)
	g := s.room().Game
	bo := s.bob.PlayerID

	s.l.TickAway()
	if !g.WallClockHeld() {
		t.Fatal("the clock runs while Bo is offline")
	}
	s.away.set(bo, "", time.Time{})
	s.l.TickAway()
	if g.WallClockHeld() {
		t.Fatal("the clock is held with every seat present")
	}
	s.away.set(bo, protocol.PresenceHidden, s.start)
	s.l.TickAway()
	if g.WallClockHeld() {
		t.Fatal("a hidden tab held the clock")
	}
	s.away.set(bo, protocol.PresenceOffline, s.start)
	s.l.TickAway()
	if !g.WallClockHeld() {
		t.Fatal("the clock runs after Bo dropped again")
	}
}

// S8-20: the away tick announces a card's timer that has run out on the
// table clock, so its "when it runs out" trigger fires while nobody acts.
func TestTheAwayTickAnnouncesAnEndedWallTimer(t *testing.T) {
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	t.Cleanup(game.SetWallClockNowForTest(func() time.Time { return now }))
	s := newAwayStack(t)
	g := s.room().Game
	s.away.set(s.bob.PlayerID, "", time.Time{})
	s.l.TickAway()
	if g.WallClockHeld() {
		t.Fatal("the clock is held with every seat present")
	}
	g.WithWriteLock(func() {
		if _, err := g.StartWallTimerForEffect(g.Seats[0].ID, uuid.New(), time.Minute); err != nil {
			t.Fatal(err)
		}
	})
	s.l.TickAway()
	if !g.WallTimersDue() && len(g.WallTimers) == 1 && g.WallTimers[0].Fired {
		t.Fatal("announced before it ran out")
	}
	now = now.Add(2 * time.Minute)
	if !g.WallTimersDue() {
		t.Fatal("not due after its length")
	}
	s.l.TickAway()
	if g.WallTimersDue() || !g.WallTimers[0].Fired {
		t.Fatal("the tick did not announce the ended timer")
	}
}
