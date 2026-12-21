package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// dead_anyway_test.go pins Config.DeadAnywayAttacks (#6724, #6791).

// deadAnywayBoard is judged-74ce2d84-1903-s1 cut down: I am on `life`
// with a 6/6 and a 4/4 and no flier, the last opponent is on 4 with
// two untapped 5/5 blockers and 8 flying power to swing back.
func deadAnywayBoard(life int, extraSeats ...protocol.PlayerView) protocol.GameView {
	cards := []protocol.CardView{
		creature(cardID(1), 0, "Hakbal", 6, 6),
		creature(cardID(2), 0, "Tracker", 4, 4),
		creature(cardID(900), 1, "Wall A", 5, 5),
		creature(cardID(901), 1, "Wall B", 5, 5),
		creature(cardID(902), 1, "Drakuseth", 5, 5, keywords("flying"), tapped()),
		creature(cardID(903), 1, "Goldspan", 3, 3, keywords("flying"), tapped()),
	}
	seats := []protocol.PlayerView{newSeat(0, withLife(life)), newSeat(1, withLife(4))}
	if len(extraSeats) == 0 {
		seats = append(seats, newSeat(2, withEliminated()), newSeat(3, withEliminated()))
	} else {
		seats = append(seats, extraSeats...)
	}
	return newView(seats, withBattlefield(cards...), withTurn(36, 0, "declare_attackers"))
}

// At 7 the fliers kill me next turn whatever stays home: swing.
func TestDeadAnywaySwingsAtTheLastOpponent(t *testing.T) {
	v := deadAnywayBoard(7)
	in := input(0, v, passMove(0), attackMove(t, 0, cardID(1), 1), attackMove(t, 0, cardID(2), 1))
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.HasSuffix(got, cardID(1)) || !strings.Contains(d.Reason, "only out") {
		t.Fatalf("decided %q (%s); the biggest attacker swings, dead anyway", got, d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.DeadAnywayAttacks = false })
	if strings.Contains(off.Reason, "only out") {
		t.Fatalf("knob off: decided %q (%s)", chose(t, in, off), off.Reason)
	}
}

// At 20 the crack-back is survivable: no desperation swing.
func TestNoDeadAnywaySwingWhenTheCrackBackIsSurvivable(t *testing.T) {
	v := deadAnywayBoard(20)
	in := input(0, v, passMove(0), attackMove(t, 0, cardID(1), 1), attackMove(t, 0, cardID(2), 1))
	if d := decideWith(t, in, nil); strings.Contains(d.Reason, "only out") {
		t.Fatalf("decided %q (%s) at 20 life", chose(t, in, d), d.Reason)
	}
}

// With two opponents left, not every crack-back comes at me: no rule.
func TestNoDeadAnywaySwingWithTwoOpponents(t *testing.T) {
	v := deadAnywayBoard(7, newSeat(2, withLife(30)), newSeat(3, withEliminated()))
	in := input(0, v, passMove(0), attackMove(t, 0, cardID(1), 1), attackMove(t, 0, cardID(2), 1))
	if d := decideWith(t, in, nil); strings.Contains(d.Reason, "only out") {
		t.Fatalf("decided %q (%s) with two opponents", chose(t, in, d), d.Reason)
	}
}
