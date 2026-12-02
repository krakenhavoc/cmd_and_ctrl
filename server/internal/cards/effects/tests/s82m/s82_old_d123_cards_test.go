package testss82m

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d123_cards_test.go — Apple of Eden, Isu Relic, S82 OLD gap batch d123
// (#5466), played through the real catalog entry.

const oldD123AppleOracle = "7849426d-895d-4dfe-a94d-b8df634618a5"

func TestOldD123AppleOfEdenIsRegisteredAndWhole(t *testing.T) {
	spec, ok := effects.Lookup(oldD123AppleOracle)
	if !ok {
		t.Fatal("Apple of Eden, Isu Relic is not registered")
	}
	if spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("completeness %s, caveats %v", spec.Completeness, spec.Caveats)
	}
}

func oldD123Activate(t *testing.T, g *game.Game, me, opp *game.Player) {
	t.Helper()
	apple := effectstest.PushCatalogPermanent(g, me.ID, "Apple of Eden, Isu Relic", "Legendary Artifact", oldD123AppleOracle, false)
	if err := g.ActivateCatalogAbility(me.ID, apple, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

func TestOldD123AppleOfEdenExilesTheHandLetsYouPlayItAndReturnsTheRest(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	land := effectstest.HandCardOf(g, opp, "Forest", "Basic Land — Forest", "", "")
	spell := effectstest.HandCardOf(g, opp, "Grizzly Bears", "Creature — Bear", "{1}{G}", "")
	before := me.Life
	oldD123Activate(t, g, me, opp)
	if me.Life != before-4 {
		t.Errorf("life %d, want %d", me.Life, before-4)
	}
	if !effectstest.InExile(g, land) || !effectstest.InExile(g, spell) || effectstest.HandSizeOf(g, opp) != 0 {
		t.Fatal("the opponent's hand was not exiled")
	}
	// Play the land: its owner draws a card.
	handBefore := effectstest.HandSizeOf(g, opp)
	me.LandDropsPerTurn = max(me.LandDropsPerTurn, 1)
	if err := g.CastSpell(me.ID, land, game.CastSpellParams{FromZone: "exile", Strict: true}); err != nil {
		t.Fatalf("play the exiled land: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.HandSizeOf(g, opp); got != handBefore+1 {
		t.Errorf("owner's hand %d after the land play, want %d (a draw)", got, handBefore+1)
	}
	// The unplayed creature goes back to its owner's hand at the end step.
	effectstest.AdvanceToStepInTurn(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.InHandOf(opp, spell) {
		t.Error("the unplayed card was not returned to its owner's hand")
	}
}

func TestOldD123AppleOfEdenCastsAnyTypeOfManaAndDrawsForTheOwner(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	spell := effectstest.HandCardOf(g, opp, "Grizzly Bears", "Creature — Bear", "{1}{G}", "")
	oldD123Activate(t, g, me, opp)
	handBefore := effectstest.HandSizeOf(g, opp)
	effectstest.FillPoolColored(me, "R", 2)
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{FromZone: "exile", Strict: true}); err != nil {
		t.Fatalf("cast the exiled card with red mana: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.HandSizeOf(g, opp); got != handBefore+1 {
		t.Errorf("owner's hand %d after the cast, want %d (a draw)", got, handBefore+1)
	}
}

func TestOldD123AppleOfEdenIsRefusedWithoutATargetOrOutsideTheMainPhase(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	apple := effectstest.PushCatalogPermanent(g, me.ID, "Apple of Eden, Isu Relic", "Legendary Artifact", oldD123AppleOracle, false)
	if err := g.ActivateCatalogAbility(me.ID, apple, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("activated with no target")
	}
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	if err := g.ActivateCatalogAbility(me.ID, apple, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)}}); err == nil {
		t.Error("activated outside a main phase")
	}
}
