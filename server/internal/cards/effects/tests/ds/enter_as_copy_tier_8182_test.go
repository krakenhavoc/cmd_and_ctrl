package testsds

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TestEssenceOfTheWildBesideKismetIsNotAnOrderPrompt — #8182, CR 616.1c: a
// static "enters as a copy" (EntersAsCopy) is applied before an opponent's
// Kismet with no order prompt, and Kismet, gathered again, taps the copy.
func TestEssenceOfTheWildBesideKismetIsNotAnOrderPrompt(t *testing.T) {
	withEnterAsCopyStatics(t)
	g := effectstest.NewCatalogGame(t)
	active := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	seedEssence(g, active.ID)
	effectstest.PushPermanentForTest(g, opp.ID, "Kismet", effectstest.KismetOracle, "Enchantment")
	for g.Turn.Step != game.StepPrecombatMain {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
	}

	id := castBear(t, g, active)
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceReplacementOrder {
			t.Fatal("asked to order Essence of the Wild's copy against Kismet (CR 616.1c applies the copy first)")
		}
	}
	got := effectstest.CopyBattlefieldCard(t, g, id)
	if got.Name != "Essence of the Wild" || !got.Tapped {
		t.Errorf("got %q tapped=%v, want a tapped Essence of the Wild", got.Name, got.Tapped)
	}
}
