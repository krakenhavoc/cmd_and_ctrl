package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// race_best_seat_test.go pins #6609's race slice (Config.RaceBestSeat):
// the two-turn race goes at the seat where its kill is surest, not the
// first seat in focus order that races.

// Seat 1 is the focus (a full hand and a tapped 5/5) and races too, but
// its untapped 2/4 flier blocks a Drake for free every turn; seat 2 has
// nothing untapped, so the whole swing connects for 8 now.
func TestRaceGoesAtTheSeatItConnectsWith(t *testing.T) {
	cards := []protocol.CardView{
		creature(cardID(1), 0, "Drake", 3, 3, keywords("flying")),
		creature(cardID(2), 0, "Drake", 3, 3, keywords("flying")),
		creature(cardID(3), 0, "Bear", 2, 2),
		creature(cardID(900), 1, "Wall of Wings", 2, 4, keywords("flying")),
		creature(cardID(901), 1, "Wurm", 5, 5, tapped()),
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(30)), newSeat(1, withLife(8), withHandCount(7)), newSeat(2, withLife(10))},
		withBattlefield(cards...), withTurn(23, 0, "declare_attackers"))
	in := input(0, v, passMove(0),
		attackMove(t, 0, cardID(1), 1), attackMove(t, 0, cardID(1), 2),
		attackMove(t, 0, cardID(2), 1), attackMove(t, 0, cardID(2), 2),
		attackMove(t, 0, cardID(3), 1), attackMove(t, 0, cardID(3), 2))
	d := decideWith(t, in, func(c *heuristic.Config) { c.AttackOpenSeats = false; c.AttackTowardKill = false })
	if got := chose(t, in, d); !strings.Contains(got, "Seat2") || !strings.Contains(d.Reason, "race") {
		t.Fatalf("decided %q (%s); the race goes at the open seat", got, d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) {
		c.AttackOpenSeats, c.AttackTowardKill, c.RaceBestSeat = false, false, false
	})
	if got := chose(t, in, off); !strings.Contains(got, "Seat1") {
		t.Fatalf("knob off: decided %q (%s); want the focus seat's race", got, off.Reason)
	}
}
