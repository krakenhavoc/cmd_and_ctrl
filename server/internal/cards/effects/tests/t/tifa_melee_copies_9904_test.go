package testst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #9904: Tifa's melee counts "each opponent you attacked this combat"
// (CR 702.121a). A creature put onto the battlefield attacking is
// attacking, but for the purposes of trigger events and effects it never
// "attacked" (CR 508.4), so the opponents Shredder's token copies are put
// onto the battlefield attacking are not counted. Before the fix Tifa read
// every creature attacking as her trigger resolved, so with Shredder's
// trigger resolving first she got +3/+3 for one opponent attacked.
func TestTifaMeleeIgnoresCreaturesPutOntoTheBattlefieldAttacking9904(t *testing.T) {
	const shredderOracle = "ee82947d-1cf0-4c53-84d4-81f81c6201ee"
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	a := g.Seats[(seat+1)%len(g.Seats)]
	effectstest.AdvanceToMain(t, g)
	tifa := effectstest.PushCatalogPermanent(g, me.ID, "Tifa, Martial Artist", "Legendary Creature — Human Monk", effectstest.TifaMartialOracle, false)
	shredder := effectstest.PushCatalogPermanent(g, me.ID, "Shredder, Shadow Master", "Legendary Creature — Human Ninja", shredderOracle, false)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	for _, id := range []uuid.UUID{tifa, shredder} {
		if err := g.DeclareAttacker(id, a.ID); err != nil {
			t.Fatalf("DeclareAttacker: %v", err)
		}
	}
	effectstest.LockInAttacks(t, g)

	// Shredder's copies first, then Tifa's melee: the order that read
	// the copies' attacks before the fix.
	prompt := effectstest.PendingOfKind(g, game.PendingChoiceTriggerOrder)
	if prompt == nil {
		t.Fatal("no trigger_order prompt for Tifa's melee and Shredder's copies")
	}
	source := map[uuid.UUID]uuid.UUID{}
	for _, it := range g.PendingTriggers {
		if it != nil {
			source[it.ID] = it.SourceCardID
		}
	}
	var first, rest []uuid.UUID
	for _, id := range prompt.TriggerOrderIDs {
		if source[id] == shredder {
			first = append(first, id)
		} else {
			rest = append(rest, id)
		}
	}
	if len(first) != 1 {
		t.Fatalf("Shredder's trigger not in the prompt: %v", prompt.TriggerOrderIDs)
	}
	if err := g.ResolveTriggerOrder(prompt.ID, prompt.Chooser, append(first, rest...)); err != nil {
		t.Fatalf("ResolveTriggerOrder: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)

	copies := 0
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.IsToken() && c.Name == "Shredder, Shadow Master" && c.AttackingTarget != uuid.Nil {
			copies++
		}
	}
	if copies != 2 {
		t.Fatalf("%d of Shredder's copies are attacking, want 2 (one per other opponent)", copies)
	}
	if got := effectstest.EffectivePower(t, g, tifa); got != 2 {
		// pushCatalogPermanent makes a 1/1; one opponent was attacked.
		t.Errorf("Tifa power %d, want 2 (1 base, +1 for the one opponent attacked)", got)
	}
}
