package testsds

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const evolutionVatOracle = "854e0e2c-06dc-4166-a48a-107e939ca91e"

func TestEvolutionVatTapsAddsACounterAndGrantsTheDoublingRow(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	vat := effectstest.B12Push(g, me.ID, "Evolution Vat", "Artifact", evolutionVatOracle, 0, 0)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	effectstest.ApaMana(me, "C", "C", "C")
	effectstest.B16Activate(t, g, me.ID, vat, 0, game.ActivateAbilityParams{Targets: effectstest.B16TargetCard(bear)})
	effectstest.PassPriorityAroundTable(t, g)
	if c, ok := effectstest.BattlefieldCard(g, bear); !ok || !c.Tapped {
		t.Error("the target creature was not tapped")
	}
	if got := effectstest.CountersOn(g, bear, game.CounterPlusOne); got != 1 {
		t.Fatalf("the creature has %d +1/+1 counters, want 1", got)
	}
	idx, ref := effectstest.GrantedActivatedIndex(t, g, bear)
	if idx < 0 {
		t.Fatal("the creature has no granted doubling row")
	}
	// Not enough mana: refused. Then {2}{G}{U} doubles 1 to 2, and 2 to 4.
	if err := g.ActivateCatalogAbility(me.ID, bear, idx, game.ActivateAbilityParams{Ref: ref, Strict: true}); err == nil {
		t.Error("the doubling row activated with an empty pool")
	}
	for want := 2; want <= 4; want *= 2 {
		effectstest.ApaMana(me, "C", "C", "G", "U")
		effectstest.B16Activate(t, g, me.ID, bear, idx, game.ActivateAbilityParams{Ref: ref})
		effectstest.PassPriorityAroundTable(t, g)
		if got := effectstest.CountersOn(g, bear, game.CounterPlusOne); got != want {
			t.Errorf("after doubling: %d counters, want %d", got, want)
		}
	}
	effectstest.AdvancePastCleanupForTest(t, g)
	if idx, _ := effectstest.GrantedActivatedIndex(t, g, bear); idx >= 0 {
		t.Error("the granted row outlived the turn")
	}
}

func TestEvolutionVatNeedsThreeMana(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	vat := effectstest.B12Push(g, me.ID, "Evolution Vat", "Artifact", evolutionVatOracle, 0, 0)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(me.ID, vat, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.B16TargetCard(bear)}); err == nil {
		t.Error("activated with an empty pool")
	}
}
