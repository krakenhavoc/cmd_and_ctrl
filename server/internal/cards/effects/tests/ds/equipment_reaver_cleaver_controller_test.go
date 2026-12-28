package testsds

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

// The equipped creature has the ability, so its controller makes the
// Treasures, not the Equipment's (CR 113.8).
func TestTheReaverCleaverGivesTheTreasuresToTheCreaturesController(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, thief, victim := g.Seats[0], g.Seats[1], g.Seats[2]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.SeedBear(g, me.ID)
	cleaver := effectstest.SeedEquipment(g, me.ID, "The Reaver Cleaver", effectstest.TheReaverCleaverOracle)
	effectstest.EquipTo(t, g, me.ID, cleaver, bear)

	// On the thief's turn, they take the creature and can attack with it.
	effectstest.AdvanceToDeclareAttackersOf(t, g, 1)
	effectstest.StealForTest(t, g, bear, thief.ID)
	for i := range g.Battlefield.Cards {
		g.Battlefield.Cards[i].SummonedThisTurn = false
	}
	if err := g.DeclareAttacker(bear, victim.ID); err != nil {
		t.Fatal(err)
	}
	effectstest.LockInAttacks(t, g)
	for i := 0; i < 40 && victim.Life == 40; i++ {
		effectstest.FinishBlockDeclarations(t, g)
		if err := g.PassPriority(); err != nil {
			t.Fatal(err)
		}
	}
	effectstest.PassPriorityAroundTable(t, g)

	count := func(p uuid.UUID) int { return effectstest.CountTreasuresControlledBy(g, p) }
	if mine, theirs := count(me.ID), count(thief.ID); mine != 0 || theirs != 3 {
		t.Errorf("the Equipment's controller made %d Treasures and the creature's %d, want 0 and 3", mine, theirs)
	}
}
