package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// graveyard_exile_stack_test.go — Config.ExileAnswersStackPick (#9671): a
// single-card graveyard exile takes the card an opposing stack item aims
// at.

// aimedReanimateBoard is sinkBoard in seat 1's step, with a 2/2 creature card
// beside the 6/6 in its graveyard and, when aimed, its Animate Dead on
// the stack at the 2/2.
func aimedReanimateBoard(step string, aimed bool) protocol.GameView {
	v := sinkBoard(step, 1)
	v.Seats[1].Graveyard.Cards[1] = creature(cardID(31), 1, "Opposing Mystic", 2, 2)
	if aimed {
		withStackItems(protocol.StackItemView{ID: "reanimate", Kind: "spell", Controller: seatID(1).String(),
			Label: "Animate Dead", Targets: []protocol.TargetRefView{{Kind: "card", ID: cardID(31)}}})(&v)
	}
	return v
}

func TestGraveyardExileAnswersTheReanimationTarget(t *testing.T) {
	const titan, mystic = "Lion Sash: exile Opposing Titan", "Lion Sash: exile Opposing Mystic"
	for _, step := range []string{"upkeep", "precombat_main", "end"} {
		in := input(0, aimedReanimateBoard(step, true), passMove(0),
			sashMove(t, cardID(1), cardID(30), "Opposing Titan"), sashMove(t, cardID(1), cardID(31), "Opposing Mystic"))
		old := withConfig(func(c *heuristic.Config) { c.ExileAnswersStackPick = false })
		if got := chose(t, in, decide(t, old, in)); got != titan {
			t.Fatalf("%s, back-out: chose %q; want it to reproduce the exile beside the target", step, got)
		}
		if d := decide(t, heuristic.New(), in); chose(t, in, d) != mystic {
			t.Errorf("%s: chose %q (%s); want the card Animate Dead aims at", step, chose(t, in, d), d.Reason)
		}
	}
	// With nothing on the stack the price is as before.
	in := input(0, aimedReanimateBoard("upkeep", false), passMove(0),
		sashMove(t, cardID(1), cardID(30), "Opposing Titan"), sashMove(t, cardID(1), cardID(31), "Opposing Mystic"))
	old := withConfig(func(c *heuristic.Config) { c.ExileAnswersStackPick = false })
	for _, l := range []string{titan, mystic} {
		if a, b := rankValue(t, heuristic.New(), in, l), rankValue(t, old, in, l); a != b {
			t.Errorf("empty stack, %s: %.2f, want %.2f as before", l, a, b)
		}
	}
}
