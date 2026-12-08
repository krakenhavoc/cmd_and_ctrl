package testsbr

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// butcher_orgg_test.go — S82 seam S10-19 (#6479): Butcher Orgg, blocked,
// divides its damage among the defending player, its blocker and a creature
// that is not blocking, with no lethal damage owed to the blocker.

const butcherOrggOracle = "6656d47a-9490-46ee-a6ed-7cbcab7539c8"

func TestButcherOrggDividesAmongTheDefenderAndTheirCreatures(t *testing.T) {
	spec, ok := effects.Lookup(butcherOrggOracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 || !spec.DividesAmongDefender {
		t.Fatalf("spec: %+v", spec)
	}
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, them := effectstest.SeatsForCombat(g)
	orgg := effectstest.B12Push(g, me.ID, "Butcher Orgg", "Creature — Orgg", butcherOrggOracle, 6, 6)
	wall := effectstest.B12Creature(g, them.ID, "Their Wall", "Creature — Wall", 0, 5)
	bear := effectstest.B12Creature(g, them.ID, "Their Bear", "Creature — Bear", 2, 2)
	effectstest.AttackIntoBlocks(t, g, them.ID, orgg)
	if err := g.DeclareBlocker(wall, orgg); err != nil {
		t.Fatalf("DeclareBlocker: %v", err)
	}
	effectstest.LockInBlocks(t, g)
	effectstest.AdvanceToStepInTurn(t, g, game.StepCombatDamage)
	var choice *game.PendingChoice
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceDamageAssignment {
			choice = c
		}
	}
	if choice == nil || choice.Chooser != me.ID || !choice.DamageAssignment.AmongDefender {
		t.Fatalf("pending choice = %+v, want the Orgg's controller asked for its division", choice)
	}
	f := choice.DamageAssignment
	if len(f.BlockerIDs) != 2 || f.BlockerIDs[0] != wall {
		t.Fatalf("recipients %v, want the Wall (blocking) first and the Bear", f.BlockerIDs)
	}
	if err := g.ResolveDamageAssignment(choice.ID, me.ID, []game.DamageAssignmentEntry{
		{BlockerID: wall, Amount: 1}, {BlockerID: bear, Amount: 2}}, 3); err != nil {
		t.Fatalf("1 to the Wall, 2 to the Bear, 3 to the player: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(bear) {
		t.Error("the Bear took 2 and is still on the battlefield")
	}
	if !g.Battlefield.Contains(wall) {
		t.Error("the Wall took 1 and left the battlefield")
	}
	if them.Life != game.StartingLife-3 {
		t.Errorf("the defender lost %d life, want 3", game.StartingLife-them.Life)
	}
}
