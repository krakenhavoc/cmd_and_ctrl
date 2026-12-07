package lobby

// wall_clock.go: the lobby's half of seam S7-27 (#6479, owner answer
// Q11 (a)). A card's real-time timer reads the table clock
// (game/wall_clock.go), which stands still while the table is paused or
// a seat is disconnected. The away tick already knows every seat's
// presence, so it holds or releases the clock on each table it looks at.

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// wallClockHeld reports whether t's table clock should stand still: the
// game is not active, or a seat a person plays (not a bot, not a seat a
// bot is standing in for) who is still in the game has no connection. A
// hidden tab is not a disconnection.
func wallClockHeld(p AwayPresence, t awayTable) bool {
	if t.room.Game.CurrentState() != game.StateActive {
		return true
	}
	for _, seat := range t.seats {
		if state, _ := p.SeatPresence(t.id, seat); state != protocol.PresenceOffline {
			continue
		}
		if !seatEliminated(t.room, seat) {
			return true
		}
	}
	return false
}

// holdWallClock holds or releases t's table clock.
func holdWallClock(p AwayPresence, t awayTable) {
	t.room.Game.SetWallClockHeld(wallClockHeld(p, t))
}

// fireWallTimers is the lobby's half of seam S8-20: a timer a card started
// that has run its length on the table clock is announced through the
// room (game.FireEndedWallTimers), so its "when it runs out" trigger goes
// on the stack while nobody acts, and the table gets the new frame.
func (l *Lobby) fireWallTimers(t awayTable) {
	if !t.room.Game.WallTimersDue() {
		return
	}
	view, seq, err := t.room.ApplyExternal(func() error {
		t.room.Game.FireEndedWallTimers()
		return nil
	})
	if err != nil || l.broadcast == nil {
		return
	}
	l.broadcast.BroadcastState(t.id, seq, view)
}
