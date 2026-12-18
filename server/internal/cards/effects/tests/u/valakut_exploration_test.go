package testsu

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	cardsv "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards/v"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// valakut_exploration_test.go — #1218: the card proof that
// b27ExiledWith plus the existing exile-with-permission and
// exile-to-graveyard primitives are enough to ship this card, with no
// new engine seam. See the doc comment on valakut_exploration.go.

func TestValakutExplorationExilesOnLandfallAndGrantsCastPermission(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.SeedPermanentWithOracle(g, me.ID, "Valakut Exploration", "Enchantment", cardsv.ValakutExplorationOracle)
	loot := effectstest.StackLibrary(me, "Stashed Bolt", "Instant", "{R}")

	effectstest.PlayLandFromHand(t, g, "Forest", "")
	effectstest.PassPriorityAroundTable(t, g)

	if !g.Exile.Contains(loot) {
		t.Fatalf("landfall should have exiled the top card of the library")
	}
	perm := effectstest.ExiledPermission(g, loot)
	if !effectstest.PermissionLive(g, perm, me.ID) {
		t.Fatalf("the controller should be able to play the exiled card")
	}
	if err := g.CastSpell(me.ID, loot, game.CastSpellParams{FromZone: "exile"}); err != nil {
		t.Errorf("casting the exiled card: %v", err)
	}
}

func TestValakutExplorationSweepsUnplayedCardsAtEndStepAndDamagesOpponents(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.SeedPermanentWithOracle(g, me.ID, "Valakut Exploration", "Enchantment", cardsv.ValakutExplorationOracle)
	loot := effectstest.StackLibrary(me, "Stashed Bolt", "Instant", "{R}")

	effectstest.PlayLandFromHand(t, g, "Forest", "")
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(loot) {
		t.Fatalf("landfall should have exiled the top card of the library")
	}

	oppLifeBefore := opp.Life
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)

	if !me.Graveyard.Contains(loot) {
		t.Errorf("the unplayed exiled card should be in its owner's graveyard")
	}
	if got := oppLifeBefore - opp.Life; got != 1 {
		t.Errorf("opponent took %d damage, want 1 (one card swept)", got)
	}
}

func TestValakutExplorationDoesNotSweepACardAlreadyPlayed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.SeedPermanentWithOracle(g, me.ID, "Valakut Exploration", "Enchantment", cardsv.ValakutExplorationOracle)
	loot := effectstest.StackLibrary(me, "Stashed Bolt", "Instant", "{R}")

	effectstest.PlayLandFromHand(t, g, "Forest", "")
	effectstest.PassPriorityAroundTable(t, g)
	if err := g.CastSpell(me.ID, loot, game.CastSpellParams{FromZone: "exile"}); err != nil {
		t.Fatalf("casting the exiled card: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)

	oppLifeBefore := opp.Life
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)

	if got := oppLifeBefore - opp.Life; got != 0 {
		t.Errorf("opponent took %d damage for a card that was already played, want 0", got)
	}
}

func TestValakutExplorationDealsNoDamageWithNothingExiled(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.SeedPermanentWithOracle(g, me.ID, "Valakut Exploration", "Enchantment", cardsv.ValakutExplorationOracle)

	oppLifeBefore := opp.Life
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)

	if got := oppLifeBefore - opp.Life; got != 0 {
		t.Errorf("opponent took %d damage with nothing exiled, want 0", got)
	}
}

// TestValakutExplorationPermissionOutlivesTheEnchantment proves the
// duration choice: "for as long as it remains exiled" is not tied to
// Valakut Exploration's own survival, unlike the sweep that depends on
// it still being there to trigger. Destroying the enchantment before
// its end step removes the thing that would have swept the card, and
// the CAST permission — granted independently, per CastPermission's
// WhileInZone duration — survives regardless.
func TestValakutExplorationPermissionOutlivesTheEnchantment(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	valakut := effectstest.SeedPermanentWithOracle(g, me.ID, "Valakut Exploration", "Enchantment", cardsv.ValakutExplorationOracle)
	loot := effectstest.StackLibrary(me, "Stashed Bolt", "Instant", "{R}")

	effectstest.PlayLandFromHand(t, g, "Forest", "")
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(loot) {
		t.Fatalf("landfall should have exiled the top card of the library")
	}

	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(valakut); err != nil {
			t.Fatalf("DestroyPermanentForEffect: %v", err)
		}
	})
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)

	if !g.Exile.Contains(loot) {
		t.Errorf("nothing should have swept the card once Valakut Exploration was gone")
	}
	perm := effectstest.ExiledPermission(g, loot)
	if !effectstest.PermissionLive(g, perm, me.ID) {
		t.Errorf("the cast permission should survive the enchantment's own departure")
	}
}

// #6790: the landfall row declares its exile as a card the library
// loses (LandfallPayoff.Mills 1), so the heuristic's landfall deck-out
// guard counts it with the draws.
func TestValakutExplorationLandfallDeclaresTheCardItTakesFromTheLibrary(t *testing.T) {
	spec, ok := effects.Lookup(cardsv.ValakutExplorationOracle)
	if !ok {
		t.Fatal("Valakut Exploration is not registered")
	}
	found := false
	for _, tr := range spec.Triggered {
		if tr.Purpose.LandfallPayoff != nil {
			found = true
			if got := tr.Purpose.LandfallPayoff.Mills; got != 1 {
				t.Errorf("landfall Mills = %d, want 1", got)
			}
		}
	}
	if !found {
		t.Fatal("no triggered row declares a landfall payoff")
	}
}
