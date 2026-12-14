package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// token_removal_test.go is #6568's Config.TokenRemovalShare: one-for-one
// removal at an opposing token.

func noTokenRemoval() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.HoldInstantRemoval = false
	c.TokenRemovalShare = 1
	return heuristic.NewWithConfig(c)
}

// myMortify is the bot's Mortify-like removal: an instant that declares
// only that it removes.
func myMortify(id string) protocol.CardView {
	c := spell(id, 0, "Mortify", "{1}{W}{B}")
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	return c
}

// The strength measurement's case: a 1/1 flying Thopter token at the
// leading seat and a 2/2 commander at another. The removal goes at the
// commander; with the share at 1 it goes at the Thopter.
func TestOneForOneRemovalPrefersTheCommanderOverAThopterToken(t *testing.T) {
	thopter := creature(cardID(1), 1, "Thopter", 1, 1, func(c *protocol.CardView) {
		c.IsToken = true
		c.Abilities = []string{"flying"}
	})
	veyran := creature(cardID(2), 2, "Veyran", 2, 2, func(c *protocol.CardView) {
		c.IsCommander = true
	})
	mine := cardID(20)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(myMortify(mine))), newSeat(1), newSeat(2)},
		withBattlefield(append([]protocol.CardView{thopter, veyran}, manaLands(3, 0, 100)...)...),
		withTurn(9, 0, "precombat_main"),
	)
	in := input(0, v, passMove(0),
		castMove(t, 0, mine, "Mortify the Thopter", cardTarget(thopter.InstanceID)),
		castMove(t, 0, mine, "Mortify Veyran", cardTarget(veyran.InstanceID)))
	// #6596: the choice of target, not its timing; instant removal is
	// otherwise held for an opponent's turn in the bot's own main phase.
	if got := chose(t, in, decide(t, noHoldRemoval(), in)); got != "Mortify Veyran" {
		t.Errorf("the heuristic chose %q, want the commander", got)
	}
	if got := chose(t, in, decide(t, noTokenRemoval(), in)); got != "Mortify the Thopter" {
		t.Errorf("with TokenRemovalShare 1 the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// A nontoken creature is priced as before.
func TestOneForOneRemovalAtANontokenIsPricedAsBefore(t *testing.T) {
	ogre := creature(cardID(1), 1, "Ogre", 3, 3)
	mine := cardID(20)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(myMortify(mine))), newSeat(1)},
		withBattlefield(append([]protocol.CardView{ogre}, manaLands(3, 0, 100)...)...),
		withTurn(9, 0, "precombat_main"),
	)
	in := input(0, v, passMove(0), castMove(t, 0, mine, "Mortify the Ogre", cardTarget(ogre.InstanceID)))
	if on, off := rankValue(t, heuristic.New(), in, "Mortify the Ogre"), rankValue(t, noTokenRemoval(), in, "Mortify the Ogre"); on != off {
		t.Errorf("removal at a nontoken Ogre priced %.3f, want %.3f as before", on, off)
	}
}
