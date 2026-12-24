package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// goaded_return_test.go is #7939's Config.GoadedReturnNeedsTwo:
// Immortal Obligation with one opponent left is a gift.

// obligationBoard is seat 0 in its precombat main phase with Immortal
// Obligation, four lands and seat 1's Grizzly Bears in seat 1's
// graveyard. `alive` opponents are left, seat 1 first.
func obligationBoard(t *testing.T, alive int) aiseat.Input {
	t.Helper()
	ob := spell(cardID(1), 0, "Immortal Obligation", "{1}{W}")
	ob.Purpose = &protocol.PurposeView{Answers: &[]string{"value"}, ReturnsGoadedToOpponent: true}
	bears := graveyardCardView(cardID(2), 1, "Grizzly Bears", "Creature — Bear", "{1}{G}")
	seats := []protocol.PlayerView{newSeat(0, withHand(ob)), newSeat(1, withGraveyard(bears)), newSeat(2), newSeat(3)}
	for i := alive + 1; i < 4; i++ {
		seats[i].Eliminated = true
		seats[i].Life = 0
	}
	v := newView(seats, withBattlefield(swamps(4, 40)...), withTurn(9, 0, "precombat_main"))
	v.Turn.PriorityHolder = 0
	m := castMove(t, 0, cardID(1), "Cast Immortal Obligation targeting Grizzly Bears", cardTarget(cardID(2)))
	return input(0, v, passMove(0), m)
}

// Heads-up the cast is declined; with the switch off it keeps the flat
// price, as in judged62's judged-3781c5f8-1535-s0.
func TestImmortalObligationHeadsUpIsAGift(t *testing.T) {
	in := obligationBoard(t, 1)
	if d := decide(t, heuristic.New(), in); d.Index != 0 {
		t.Errorf("one opponent left: chose %q (%s), want a pass", in.Moves[d.Index].Label, d.Reason)
	}
	off := withConfig(func(c *heuristic.Config) { c.GoadedReturnNeedsTwo = false })
	if d := decide(t, off, in); d.Index != 1 {
		t.Errorf("switch off: chose %q (%s), want the old cast (the test no longer shows the difference)", in.Moves[d.Index].Label, d.Reason)
	}
}

// With another opponent for the creature to attack, the cast keeps its
// price.
func TestImmortalObligationKeepsItsPriceInMultiplayer(t *testing.T) {
	in := obligationBoard(t, 2)
	on := rankValue(t, heuristic.New(), in, "Cast Immortal Obligation targeting Grizzly Bears")
	off := rankValue(t, withConfig(func(c *heuristic.Config) { c.GoadedReturnNeedsTwo = false }), in, "Cast Immortal Obligation targeting Grizzly Bears")
	if on != off {
		t.Errorf("two opponents left: %.2f with the switch, %.2f without; want the same", on, off)
	}
}
