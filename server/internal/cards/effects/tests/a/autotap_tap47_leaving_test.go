package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap47_leaving_test.go — tap47 (#8166): paying for an ability
// that takes its own card out of the hand counted that card as held.
// Cycling Miscalculation ({2}) beside three Plains, an Island and a held
// {W}{W} kept the Island "for" Miscalculation and tapped two Plains when
// the Island came last, so the {W}{W} was stranded.

const (
	tap47MiscalculationOracle = "9078db26-3a54-4a11-9aae-e45c38da7226"
	tap47WritOfPassageOracle  = "1ea7f839-e3b8-4aff-b850-c0a98b06ae14"
)

func tap47Row(t *testing.T, oracle, prefix string) (int, game.ActivatedAbilityShape) {
	t.Helper()
	for i, ab := range game.ActivatedAbilitiesForCard(game.Card{OracleID: oracle}) {
		if len(ab.Label) >= len(prefix) && ab.Label[:len(prefix)] == prefix {
			return i, ab
		}
	}
	t.Fatalf("no %q row on %s", prefix, oracle)
	return -1, game.ActivatedAbilityShape{}
}

func TestAutoTapCyclingDoesNotHoldTheCycledCard(t *testing.T) {
	for _, islandFirst := range []bool{true, false} {
		g, me, _ := effectstest.SpendTable(t)
		island := uuid.Nil
		pushIsland := func() {
			island = effectstest.PushCatalogPermanent(g, me.ID, "Island", "Basic Land — Island", "", false)
		}
		if islandFirst {
			pushIsland()
		}
		for i := 0; i < 3; i++ {
			effectstest.PushCatalogPermanent(g, me.ID, "Plains", "Basic Land — Plains", "", false)
		}
		if !islandFirst {
			pushIsland()
		}
		ww := effectstest.HandSpell(me, "Double Blessing", "Instant", "{W}{W}")
		misc := uuid.New()
		me.Hand.PushTop(game.Card{InstanceID: misc, Name: "Miscalculation", TypeLine: "Instant",
			OracleID: tap47MiscalculationOracle, ManaCost: "{1}{U}", Owner: me.ID, Controller: me.ID})
		idx, _ := tap47Row(t, tap47MiscalculationOracle, "Cycling")
		if err := g.ActivateCatalogAbility(me.ID, misc, idx, game.ActivateAbilityParams{Strict: true, AutoTap: true}); err != nil {
			t.Fatalf("island first %v: cycling: %v", islandFirst, err)
		}
		assertTapped(t, g, island, true, "the Island")
		effectstest.ResolveTopOfStack(t, g)
		if err := g.CastSpell(me.ID, ww, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
			t.Errorf("island first %v: the {W}{W} after cycling: %v", islandFirst, err)
		}
	}
}

// The mark: cycling moves its card out of the hand, forecast's reveal
// leaves it there, and nothing on the battlefield is marked.
func TestWithSourceLeavingMarksOnlyAbilitiesThatMoveTheirCard(t *testing.T) {
	_, cycling := tap47Row(t, tap47MiscalculationOracle, "Cycling")
	_, forecast := tap47Row(t, tap47WritOfPassageOracle, "Forecast")
	if !cycling.Cost.DiscardSelf {
		t.Fatal("cycling's cost does not discard its card")
	}
	if forecast.Cost.DiscardSelf || forecast.Cost.ExileSelf || forecast.Cost.BottomSelf || forecast.Ninjutsu {
		t.Fatal("forecast's row moves its card")
	}
	if !game.SourceLeavesForTest(cycling, game.ZoneHand) {
		t.Error("cycling from the hand is not marked")
	}
	if game.SourceLeavesForTest(forecast, game.ZoneHand) {
		t.Error("forecast from the hand is marked")
	}
	if game.SourceLeavesForTest(cycling, game.ZoneBattlefield) {
		t.Error("a battlefield row is marked")
	}
}
