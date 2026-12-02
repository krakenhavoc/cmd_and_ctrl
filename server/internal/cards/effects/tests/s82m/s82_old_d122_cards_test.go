package testss82m

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d122_cards_test.go — Snow-Covered Wastes, S82 OLD gap batch d122
// (#5467), played through the real catalog entry.

const oldD122SnowWastesOracle = "46a07b53-ff58-4bd6-80dd-ded2eb0e29a3"

func TestOldD122SnowCoveredWastesIsRegisteredAndWhole(t *testing.T) {
	spec, ok := effects.Lookup(oldD122SnowWastesOracle)
	if !ok {
		t.Fatal("Snow-Covered Wastes is not registered")
	}
	if spec.Name != "Snow-Covered Wastes" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("name %q, completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
}

func TestOldD122SnowCoveredWastesTapsForColourlessAndOnlyOnce(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	land := effectstest.PushCatalogPermanent(g, me.ID, "Snow-Covered Wastes", "Basic Snow Land", oldD122SnowWastesOracle, false)
	if err := g.ActivateManaAbility(me.ID, land, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("tap: %v", err)
	}
	if cols := effectstest.Batch01PoolColors(me); len(cols) != 1 || cols[0] != "C" {
		t.Errorf("pool %v, want {C}", cols)
	}
	if err := g.ActivateManaAbility(me.ID, land, 0, game.ManaAbilityParams{}); err == nil {
		t.Error("a tapped land made mana again")
	}
}
