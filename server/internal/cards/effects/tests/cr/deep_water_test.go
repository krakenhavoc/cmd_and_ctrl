package testscr

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// deep_water_test.go — S82 seam land-mana-type-replacement (#5458, #5638):
// Deep Water driven through the engine.

const (
	deepWaterOracle = "cf9ef041-5396-4f18-8233-42d667db0888"
	deepWastes      = "05d24b0c-904a-46b6-b42a-96a4d91a0dd4"
)

func TestDeepWaterIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(deepWaterOracle)
	if !ok {
		t.Fatal("Deep Water is not in the catalog")
	}
	if spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("completeness %v with %d caveats, want Full with none", spec.Completeness, len(spec.Caveats))
	}
}

// CR 106.1b, 106.12b: after the activation my Forest and my Wastes make {U};
// an opponent's Forest still makes {G}.
func TestDeepWaterMakesYourLandsProduceBlueColorlessIncluded(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	water := effectstest.PushCatalogPermanent(g, me.ID, "Deep Water", "Enchantment", deepWaterOracle, false)
	forest := effectstest.SeedLandOnBattlefield(g, me.ID, "Forest", "Basic Land — Forest")
	wastes := effectstest.PushCatalogPermanent(g, me.ID, "Wastes", "Basic Land", deepWastes, false)
	theirs := effectstest.SeedLandOnBattlefield(g, opp.ID, "Forest", "Basic Land — Forest")
	effectstest.AdvanceToMain(t, g)
	effectstest.RavB2MustActivate(t, g, me.ID, water, 0, game.ActivateAbilityParams{}, "U")
	g.WithWriteLock(func() { me.ManaPool = nil; opp.ManaPool = nil })
	effectstest.TapForMana(t, g, me.ID, forest)
	effectstest.TapForMana(t, g, me.ID, wastes)
	if got := effectstest.SortedPool(me); len(got) != 2 || got[0] != "U" || got[1] != "U" {
		t.Fatalf("my Forest and Wastes made %v, want {U}{U}", got)
	}
	effectstest.TapForMana(t, g, opp.ID, theirs)
	if got := effectstest.SortedPool(opp); len(got) != 1 || got[0] != "G" {
		t.Fatalf("an opponent's Forest made %v, want {G}", got)
	}
}

// Before the activation, and on a later turn, the Wastes makes {C}.
func TestDeepWaterLastsUntilEndOfTurnOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	water := effectstest.PushCatalogPermanent(g, me.ID, "Deep Water", "Enchantment", deepWaterOracle, false)
	wastes := effectstest.PushCatalogPermanent(g, me.ID, "Wastes", "Basic Land", deepWastes, false)
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() { me.ManaPool = nil })
	effectstest.TapForMana(t, g, me.ID, wastes)
	if got := effectstest.SortedPool(me); len(got) != 1 || got[0] != "C" {
		t.Fatalf("without the activation the Wastes made %v, want {C}", got)
	}
	effectstest.RavB2MustActivate(t, g, me.ID, water, 0, game.ActivateAbilityParams{}, "U")
	effectstest.StepToSeat(t, g, 0, game.StepUpkeep)
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() { me.ManaPool = nil })
	effectstest.TapForMana(t, g, me.ID, wastes)
	if got := effectstest.SortedPool(me); len(got) != 1 || got[0] != "C" {
		t.Fatalf("next turn the Wastes made %v, want {C}", got)
	}
}

// The ability costs {U}: an empty pool can't activate it.
func TestDeepWaterNeedsBlueToActivate(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	water := effectstest.PushCatalogPermanent(g, me.ID, "Deep Water", "Enchantment", deepWaterOracle, false)
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() { me.ManaPool = nil })
	if err := effectstest.RavB2Activate(t, g, me.ID, water, 0, game.ActivateAbilityParams{}, "G"); err == nil {
		t.Fatal("{G} paid {U}")
	}
}
