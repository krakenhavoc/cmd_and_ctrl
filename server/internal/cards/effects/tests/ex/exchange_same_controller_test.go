package testsex

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CR 701.12b: "If, on the other hand, those permanents are controlled by the
// same player, the exchange effect does nothing." A creature borrowed until
// end of turn and exchanged with your own goes home as the turn ends.
func TestRoleReversalOnTwoPermanentsOfOnePlayerDoesNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := effectstest.CtrlPushCreature(g, me.ID, "Mine")
	borrowed := effectstest.CtrlPushCreature(g, opp.ID, "Borrowed")
	effectstest.StealForTest(t, g, borrowed, me.ID)
	effectstest.CastCatalogSpell(t, g, "Role Reversal", "Sorcery", "8be783b2-7394-411a-8ab5-a8fffe8d714c",
		[]game.TargetRef{{Kind: game.TargetCard, ID: mine, Slot: 0}, {Kind: game.TargetCard, ID: borrowed, Slot: 1}})
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.ControllerOf(t, g, borrowed); got != me.ID {
		t.Fatalf("the borrowed creature left before the turn ended: controller %v", got)
	}
	effectstest.AdvanceToNextSeatsTurn(t, g)
	if got := effectstest.ControllerOf(t, g, borrowed); got != opp.ID {
		t.Error("the borrowed creature stayed for good: an exchange between two permanents of one player did something")
	}
	if got := effectstest.ControllerOf(t, g, mine); got != me.ID {
		t.Errorf("the other creature changed hands: controller %v", got)
	}
}
