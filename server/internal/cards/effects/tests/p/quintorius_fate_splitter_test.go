package testsp

import (
	"github.com/google/uuid"

	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const quintoriusOracle = "cfdfdcfa-af0f-44d9-938e-395de3e6cbd1"

// The turn Quintorius enters, each of your planeswalkers may activate
// twice (not three times); on your next turn the limit is one again.
func TestQuintoriusFateSplitterTwiceOnlyTheTurnItEntered(t *testing.T) {
	g, me, _ := effectstest.SpendTable(t)
	c := effectstest.GuffbChandra(g, me.ID)
	q := effectstest.CastCatalogSpell(t, g, "Quintorius, Fate Splitter", "Legendary Planeswalker — Quintorius", quintoriusOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.OnBattlefieldByID(g, q) {
		t.Fatal("Quintorius did not resolve")
	}
	effectstest.B16Activate(t, g, me.ID, c, effectstest.GuffbChandraAddRR, game.ActivateAbilityParams{})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.B16Activate(t, g, me.ID, c, effectstest.GuffbChandraAddRR, game.ActivateAbilityParams{})
	effectstest.PassPriorityAroundTable(t, g)
	if err := g.ActivateCatalogAbility(me.ID, c, effectstest.GuffbChandraAddRR, game.ActivateAbilityParams{}); err == nil {
		t.Fatal("a third activation was allowed")
	}
	if got := effectstest.LoyaltyOf(g, c); got != 6 {
		t.Errorf("Chandra loyalty %d, want 6 after two +1s", got)
	}

	effectstest.PassTurnsTo(t, g, 0)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	effectstest.B16Activate(t, g, me.ID, c, effectstest.GuffbChandraAddRR, game.ActivateAbilityParams{})
	effectstest.PassPriorityAroundTable(t, g)
	if err := g.ActivateCatalogAbility(me.ID, c, effectstest.GuffbChandraAddRR, game.ActivateAbilityParams{}); err == nil {
		t.Fatal("a second activation was allowed on a later turn")
	}
}

// A Quintorius that did not enter this turn grants nothing.
func TestQuintoriusFateSplitterNotEnteredThisTurnGrantsNothing(t *testing.T) {
	g, me, _ := effectstest.SpendTable(t)
	effectstest.GuffbWalker(g, me.ID, "Quintorius, Fate Splitter", "Legendary Planeswalker — Quintorius", quintoriusOracle, 5)
	c := effectstest.GuffbChandra(g, me.ID)
	effectstest.B16Activate(t, g, me.ID, c, effectstest.GuffbChandraAddRR, game.ActivateAbilityParams{})
	effectstest.PassPriorityAroundTable(t, g)
	if err := g.ActivateCatalogAbility(me.ID, c, effectstest.GuffbChandraAddRR, game.ActivateAbilityParams{}); err == nil {
		t.Fatal("a second activation was allowed without Quintorius entering this turn")
	}
}

// −3: the Cadet is made first, so it gets the counter with the rest.
func TestQuintoriusFateSplitterCadetGetsTheCounter(t *testing.T) {
	g, me, opp := effectstest.SpendTable(t)
	q := effectstest.GuffbWalker(g, me.ID, "Quintorius, Fate Splitter", "Legendary Planeswalker — Quintorius", quintoriusOracle, 5)
	bear := effectstest.PushVanillaCreature(g, me.ID, "My Bear", 2, 2)
	theirs := effectstest.PushVanillaCreature(g, opp.ID, "Their Bear", 2, 2)
	effectstest.B16Activate(t, g, me.ID, q, 2, game.ActivateAbilityParams{})
	effectstest.PassPriorityAroundTable(t, g)
	cadet := effectstest.FindBattlefieldByName(g, "Cadet")
	if cadet == uuid.Nil {
		t.Fatal("no Cadet token")
	}
	for id, want := range map[uuid.UUID]int{cadet: 1, bear: 1, theirs: 0} {
		if got := effectstest.CountersOf(t, g, id); got != want {
			t.Errorf("%v has %d +1/+1 counters, want %d", id, got, want)
		}
	}
	if got := effectstest.LoyaltyOf(g, q); got != 2 {
		t.Errorf("Quintorius loyalty %d, want 2", got)
	}
}

// 0: proliferate, then gain 3 life.
func TestQuintoriusFateSplitterZeroGainsThree(t *testing.T) {
	g, me, _ := effectstest.SpendTable(t)
	q := effectstest.GuffbWalker(g, me.ID, "Quintorius, Fate Splitter", "Legendary Planeswalker — Quintorius", quintoriusOracle, 5)
	life := me.Life
	effectstest.B16Activate(t, g, me.ID, q, 0, game.ActivateAbilityParams{})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.SettleAnsweringProliferate(t, g)
	if me.Life != life+3 {
		t.Errorf("life %d, want %d", me.Life, life+3)
	}
}
