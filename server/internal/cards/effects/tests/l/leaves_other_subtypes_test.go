package testsl

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// An Aura that makes a creature "a Dragon" replaces its creature types alone:
// its other subtypes stay (CR 205.1a, #9115).
func TestAnAuraThatSetsACreatureTypeKeepsTheOtherSubtypes(t *testing.T) {
	for _, tc := range []struct {
		aura, typeLine, keeps, loses, gains string
	}{
		{"Eye of Nidhogg", "Land Creature — Forest Dryad", "Forest", "Dryad", "Dragon"},
		{"Eye of Nidhogg", "Enchantment Creature — Saga Unicorn", "Saga", "Unicorn", "Dragon"},
		{"Coalition Flag", "Artifact Creature — Equipment Golem", "Equipment", "Golem", "Flagbearer"},
		// Its ruling: another artifact subtype stays, a Shrine does not.
		{"Darksteel Mutation", "Artifact Creature — Equipment Golem", "Equipment", "Golem", "Insect"},
		{"Darksteel Mutation", "Enchantment Creature — Shrine Bear", "", "Shrine", "Insect"},
		{"Kenrith's Transformation", "Artifact Creature — Equipment Golem", "", "Equipment", "Elk"},
	} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		host := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Host", TypeLine: tc.typeLine, Power: 2, Toughness: 2})
		effectstest.Enchant(t, g, tc.aura, lastHostOracle(t, tc.aura), host)
		c := effectstest.LayeredCard(t, g, host)
		if tc.keeps != "" && !c.HasSubtype(tc.keeps) {
			t.Errorf("%s on %q: it is no longer a %s", tc.aura, tc.typeLine, tc.keeps)
		}
		if c.HasSubtype(tc.loses) || !c.HasSubtype(tc.gains) {
			t.Errorf("%s on %q: %s %v, %s %v, want false and true", tc.aura, tc.typeLine, tc.loses, c.HasSubtype(tc.loses), tc.gains, c.HasSubtype(tc.gains))
		}
	}
}

// Duplicant takes creature types from the exiled card; it keeps the other
// subtypes it has.
func TestDuplicantKeepsItsOtherSubtypes(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	wurm := effectstest.B12Creature(g, opp.ID, "Wurm", "Creature — Wurm", 6, 6)
	duplicant := effectstest.B20CastCreature(t, g, me, "Duplicant", "Artifact Creature — Equipment Shapeshifter", lastHostOracle(t, "Duplicant"), 2, 4)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestPickTarget(g, me.ID) != nil {
		effectstest.AnswerTriggerTargets(t, g, me.ID, wurm)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for range 2 {
		if lastHostOn(g, wurm) {
			effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
			effectstest.PassPriorityAroundTable(t, g)
		}
	}
	c := effectstest.LayeredCard(t, g, duplicant)
	if !c.HasSubtype("Wurm") || !c.HasSubtype("Equipment") || !c.HasSubtype("Shapeshifter") {
		t.Errorf("Wurm %v, Equipment %v, Shapeshifter %v, want all three", c.HasSubtype("Wurm"), c.HasSubtype("Equipment"), c.HasSubtype("Shapeshifter"))
	}
}
