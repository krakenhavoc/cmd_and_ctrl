package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_removal_test.go is #6566's Config.PriceOwnRemoval: removal aimed at
// the bot's own permanent.

func noOwnRemoval() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceOwnRemoval = false
	return heuristic.NewWithConfig(c)
}

// myThroat is the bot's Go for the Throat-like removal: an instant that
// declares only that it removes.
func myThroat(id string, answers ...string) protocol.CardView {
	c := spell(id, 0, "Go for the Throat", "{1}{B}")
	c.Purpose = &protocol.PurposeView{Answers: &answers}
	return c
}

// The strength measurement's case: no opponent controls a creature, so
// the removal's only picks are the bot's own Sphinx and Mulldrifter. It is
// held; with the price off it destroys its own Sphinx.
func TestRemovalIsHeldWhenOnlyItsOwnCreaturesAreTargets(t *testing.T) {
	sphinx := creature(cardID(1), 0, "Consecrated Sphinx", 4, 6)
	drifter := creature(cardID(2), 0, "Mulldrifter", 2, 2)
	mine := cardID(20)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(myThroat(mine, "remove"))), newSeat(1), newSeat(2)},
		withBattlefield(append([]protocol.CardView{sphinx, drifter}, manaLands(2, 0, 100)...)...),
		withTurn(7, 0, "precombat_main"),
	)
	in := input(0, v, passMove(0),
		castMove(t, 0, mine, "Throat the Sphinx", cardTarget(sphinx.InstanceID)),
		castMove(t, 0, mine, "Throat the Mulldrifter", cardTarget(drifter.InstanceID)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want to keep its removal", got)
	}
	if got := chose(t, in, decide(t, noOwnRemoval(), in)); got == "Pass priority" {
		t.Errorf("with PriceOwnRemoval off the heuristic passed; the test no longer shows the difference")
	}
}

// An opposing creature is still the removal's target, and is priced as it
// was.
func TestRemovalStillGoesAtAnOpposingCreature(t *testing.T) {
	sphinx := creature(cardID(1), 0, "Consecrated Sphinx", 4, 6)
	ogre := creature(cardID(2), 1, "Ogre", 3, 3)
	mine := cardID(20)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(myThroat(mine, "remove"))), newSeat(1)},
		withBattlefield(append([]protocol.CardView{sphinx, ogre}, manaLands(2, 0, 100)...)...),
		withTurn(7, 0, "precombat_main"),
	)
	in := input(0, v, passMove(0),
		castMove(t, 0, mine, "Throat the Sphinx", cardTarget(sphinx.InstanceID)),
		castMove(t, 0, mine, "Throat the Ogre", cardTarget(ogre.InstanceID)))
	// #6596: the choice of target, not its timing; instant removal is
	// otherwise held for an opponent's turn in the bot's own main phase.
	if got := chose(t, in, decide(t, noHoldRemoval(), in)); got != "Throat the Ogre" {
		t.Errorf("the heuristic chose %q, want the Ogre", got)
	}
	on := rankValue(t, heuristic.New(), in, "Throat the Ogre")
	off := rankValue(t, noOwnRemoval(), in, "Throat the Ogre")
	if on != off {
		t.Errorf("removal at an opposing Ogre priced %.3f, want %.3f as before", on, off)
	}
}

// A spell that also declares it protects (a bounce that saves) keeps the
// flat price of a pick of its own permanent.
func TestAProtectingSpellKeepsItsOwnPickPrice(t *testing.T) {
	sphinx := creature(cardID(1), 0, "Consecrated Sphinx", 4, 6)
	mine := cardID(20)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(myThroat(mine, "protect", "remove"))), newSeat(1)},
		withBattlefield(append([]protocol.CardView{sphinx}, manaLands(2, 0, 100)...)...),
		withTurn(7, 0, "precombat_main"),
	)
	in := input(0, v, passMove(0), castMove(t, 0, mine, "Bounce the Sphinx", cardTarget(sphinx.InstanceID)))
	on := rankValue(t, heuristic.New(), in, "Bounce the Sphinx")
	off := rankValue(t, noOwnRemoval(), in, "Bounce the Sphinx")
	if on != off {
		t.Errorf("a protecting spell at its own Sphinx priced %.3f, want %.3f as before", on, off)
	}
}
