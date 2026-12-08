package testsu

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const wickerwingOracle = "3449b0e5-532c-4b4b-9d1b-1b6672f560d7"

func wickerwingTable(t *testing.T) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g, me, _ := effectstest.SpendTable(t)
	effectstest.PushCatalogPermanent(g, me.ID, "Wickerwing Effigy", "Artifact Creature — Scarecrow", wickerwingOracle, false)
	bear := effectstest.PushLibraryCard(me, game.Card{
		Name: "Library Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{G}",
		Colors: []string{"G"}, Power: 2, Toughness: 2,
	})
	return g, me, bear
}

// A creature spell cast from the top of your library becomes a black
// Bird in addition, with flying and base 1/1, and the permanent keeps it.
func TestWickerwingEffigyChangesACreatureCastFromTheLibrary(t *testing.T) {
	g, me, bear := wickerwingTable(t)
	if err := g.CastSpell(me.ID, bear, game.CastSpellParams{FromZone: "library"}); err != nil {
		t.Fatalf("cast from the top of the library: %v", err)
	}
	// The trigger resolves first, while the spell is on the stack.
	effectstest.PassPriorityAroundTable(t, g)
	spell := effectstest.LayeredCard(t, g, bear).Effective()
	if !slices.Contains(spell.Colors, "B") || !slices.Contains(spell.Colors, "G") {
		t.Errorf("spell colours %v, want black in addition to green", spell.Colors)
	}
	if !slices.Contains(spell.Subtypes, "Bird") || !slices.Contains(spell.Subtypes, "Bear") {
		t.Errorf("spell subtypes %v, want Bird in addition to Bear", spell.Subtypes)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.OnBattlefieldByID(g, bear) {
		t.Fatal("the creature did not resolve")
	}
	c := effectstest.LayeredCard(t, g, bear)
	eff := c.Effective()
	if !slices.Contains(eff.Colors, "B") || !slices.Contains(eff.Colors, "G") {
		t.Errorf("colours %v, want black and green", eff.Colors)
	}
	if !slices.Contains(eff.Subtypes, "Bird") || !slices.Contains(eff.Subtypes, "Bear") {
		t.Errorf("subtypes %v, want Bird and Bear", eff.Subtypes)
	}
	if !game.HasKeyword(&c, "flying") {
		t.Error("the creature has no flying")
	}
	if p, tough := effectstest.EffectivePTOf(t, g, bear); p != 1 || tough != 1 {
		t.Errorf("P/T %d/%d, want 1/1", p, tough)
	}
}

// A creature cast from the hand is not changed.
func TestWickerwingEffigyLeavesACreatureCastFromTheHand(t *testing.T) {
	g, me, _ := wickerwingTable(t)
	hand := effectstest.CastCatalogSpell(t, g, "Hand Bear", "Creature — Bear", "", nil)
	_ = me
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.LayeredCard(t, g, hand)
	if game.HasKeyword(&c, "flying") || slices.Contains(c.Effective().Subtypes, "Bird") {
		t.Error("a creature cast from the hand was changed")
	}
}
