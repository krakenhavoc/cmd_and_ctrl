package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam10_01_test.go — S82 GAP10 seam S10-01 and batch j002 (#6479):
// characteristics that hold in every zone. Each test plays the real catalog
// entry.

const s1001Valko = "d1dbf5f2-4925-45df-a822-fdb1afd841d3"

func s1001Find(g *game.Game, id uuid.UUID) game.Card {
	var out game.Card
	g.ReadSnapshot(func() {
		if c, ok := g.LookupCardForEffect(id); ok {
			out = c
		}
	})
	return out
}

// --- Valko Indorian, Researcher --------------------------------------------

// Artifacts and enchantments its controller owns become both types in the
// hand, the library, the graveyard and on the battlefield; an opponent's and
// a creature card are untouched. Without Valko they are their printed selves.
func TestS1001ValkoMakesYourArtifactsAndEnchantmentsBothTypesEverywhere(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	relic := effectstest.HandCard(me, "Relic", "Artifact")
	aura := uuid.New()
	grave := uuid.New()
	bear := effectstest.HandCard(me, "Bear", "Creature — Bear")
	theirs := effectstest.HandCard(opp, "Their Relic", "Artifact")
	g.WithWriteLock(func() {
		me.Library.PushTop(game.Card{InstanceID: aura, Name: "Aura", TypeLine: "Enchantment — Aura", Owner: me.ID, Controller: me.ID})
		me.Graveyard.PushTop(game.Card{InstanceID: grave, Name: "Old Relic", TypeLine: "Artifact", Owner: me.ID, Controller: me.ID})
	})
	onBoard := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Board Relic", TypeLine: "Artifact", Owner: me.ID, Controller: me.ID})
	if s1001Find(g, relic).IsEnchantment() {
		t.Fatal("an artifact is an enchantment before Valko")
	}
	effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Valko Indorian, Researcher", "Legendary Creature — Human Wizard", s1001Valko, false)
	g.RunStateChecksForTest()
	for _, id := range []uuid.UUID{relic, aura, grave, onBoard} {
		c := s1001Find(g, id)
		if !c.IsArtifact() || !c.IsEnchantment() {
			t.Errorf("%s is not both an artifact and an enchantment", c.Name)
		}
	}
	if c := s1001Find(g, bear); c.IsArtifact() || c.IsEnchantment() {
		t.Error("a creature card became an artifact or an enchantment")
	}
	if c := s1001Find(g, theirs); c.IsEnchantment() {
		t.Error("an opponent's artifact became an enchantment")
	}
}

// "Whenever you cast an artifact or enchantment spell, put a +1/+1 counter
// on Valko Indorian." A creature spell does not count.
func TestS1001ValkoGrowsWhenYouCastAnArtifactOrEnchantment(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	valko := effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Valko Indorian, Researcher", "Legendary Creature — Human Wizard", s1001Valko, false)
	effectstest.CastFromHandForTest(t, g, me, "Bauble", "Artifact", "{0}", "", game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if got := s1001Find(g, valko).Counters[game.CounterPlusOne]; got != 1 {
		t.Fatalf("Valko has %d +1/+1 counters after an artifact spell, want 1", got)
	}
	effectstest.CastFromHandForTest(t, g, me, "Zero Bear", "Creature — Bear", "{0}", "", game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if got := s1001Find(g, valko).Counters[game.CounterPlusOne]; got != 1 {
		t.Fatalf("Valko has %d +1/+1 counters after a creature spell, want still 1", got)
	}
}
