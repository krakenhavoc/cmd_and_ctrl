package lobby

import (
	"testing"
	"time"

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
