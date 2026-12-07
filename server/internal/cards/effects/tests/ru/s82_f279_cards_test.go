package testsru

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

// s82_f279_cards_test.go — gap7 batch f279 (#6479).

const f279ScissorsLizardOracle = "c0bb1f84-41b6-4465-93aa-089fc1645527"

func TestF279ScissorsLizardStopsPaperTigerFromAttacking(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	effectstest.B12Push(g, me.ID, "Scissors Lizard", "Artifact Creature — Lizard", f279ScissorsLizardOracle, 4, 3)
	tiger := effectstest.B12Creature(g, me.ID, "Paper Tiger", "Artifact Creature — Cat", 4, 3)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToDeclareAttackersOf(t, g, 0)
	if err := g.DeclareAttacker(tiger, opp.ID); err == nil {
		t.Error("Paper Tiger was allowed to attack")
	}
	if err := g.DeclareAttacker(bear, opp.ID); err != nil {
		t.Errorf("a Bear could not attack: %v", err)
	}
}
