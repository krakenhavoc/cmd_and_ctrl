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

const (
	s1001Valko  = "d1dbf5f2-4925-45df-a822-fdb1afd841d3"
	s1001Cygnet = "8562a27c-f858-460c-a57e-2a45edb668b3"
)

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

// --- Awestruck Cygnet --------------------------------------------------------

func s1001CygnetCard(owner uuid.UUID) game.Card {
	return game.Card{InstanceID: uuid.New(), Name: "Awestruck Cygnet", TypeLine: "Creature — Bird Scout", ManaCost: "{W}",
		Power: 2, Toughness: 1, PrintedPTKnown: true, OracleID: s1001Cygnet, Owner: owner, Controller: owner}
}

func s1001Intensify(g *game.Game, n int, ids ...uuid.UUID) {
	g.WithWriteLock(func() { g.IntensifyForEffect("test", n, ids...) })
}

// In a hand the card is Awestruck Cygnet until its intensity is 3, then
// Radiant Swan, a 4/4 with flying and vigilance, by name too.
func TestS1001CygnetIsRadiantSwanInHandAtIntensityThree(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	c := s1001CygnetCard(me.ID)
	g.WithWriteLock(func() { me.Hand.PushTop(c) })
	s1001Intensify(g, 2, c.InstanceID)
	got := s1001Find(g, c.InstanceID)
	if eff := got.Effective(); eff.Name != "Awestruck Cygnet" || eff.Power != 2 || game.HasKeyword(&got, "flying") {
		t.Fatalf("at intensity 2: %q %d/%d flying=%v", eff.Name, eff.Power, eff.Toughness, game.HasKeyword(&got, "flying"))
	}
	s1001Intensify(g, 1, c.InstanceID)
	got = s1001Find(g, c.InstanceID)
	eff := got.Effective()
	if eff.Name != "Radiant Swan" || eff.Power != 4 || eff.Toughness != 4 {
		t.Fatalf("at intensity 3: %q %d/%d, want Radiant Swan 4/4", eff.Name, eff.Power, eff.Toughness)
	}
	if !game.HasKeyword(&got, "flying") || !game.HasKeyword(&got, "vigilance") {
		t.Fatal("Radiant Swan in hand lacks flying or vigilance")
	}
	if !game.HasName(got, "Radiant Swan") || game.HasName(got, "Awestruck Cygnet") {
		t.Fatalf("names %v, want only Radiant Swan", game.NamesOf(got))
	}
	// A card that has perpetually lost its abilities has no such ability.
	g.WithWriteLock(func() {
		_ = g.PerpetuallyModifyForEffect(c.InstanceID, "test", game.Mod{Kind: game.ModLoseAllAbilities})
	})
	if n := s1001Find(g, c.InstanceID).Effective().Name; n != "Awestruck Cygnet" {
		t.Fatalf("after losing all abilities the card is %q", n)
	}
}

// On the battlefield the same sentence is the card's statics on itself.
func TestS1001CygnetIsRadiantSwanOnTheBattlefield(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	id := effectstest.EnterCard(t, g, me.ID, s1001CygnetCard(me.ID))
	s1001Intensify(g, 3, id)
	g.RunStateChecksForTest()
	got := s1001Find(g, id)
	eff := got.Effective()
	if eff.Name != "Radiant Swan" || eff.Power != 4 || eff.Toughness != 4 || !game.HasKeyword(&got, "vigilance") {
		t.Fatalf("permanent at intensity 3: %q %d/%d vigilance=%v", eff.Name, eff.Power, eff.Toughness, game.HasKeyword(&got, "vigilance"))
	}
}

// Another flier entering intensifies every card you own named Awestruck
// Cygnet, in every zone; a Radiant Swan in hand is not named so and stays.
// Once the permanent is Radiant Swan itself, the trigger does nothing.
func TestS1001CygnetIntensifiesCardsYouOwnNamedAwestruckCygnet(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	inHand := s1001CygnetCard(me.ID)
	swan := s1001CygnetCard(me.ID)
	g.WithWriteLock(func() {
		me.Hand.PushTop(inHand)
		me.Hand.PushTop(swan)
	})
	s1001Intensify(g, 3, swan.InstanceID)
	onBoard := effectstest.EnterCard(t, g, me.ID, s1001CygnetCard(me.ID))
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.EnterCard(t, g, me.ID, game.Card{Name: "Bird", TypeLine: "Creature — Bird", Power: 1, Toughness: 1, Keywords: []string{"flying"}})
	effectstest.PassPriorityAroundTable(t, g)
	g.ReadSnapshot(func() {
		if n := g.IntensityForEffect(onBoard); n != 1 {
			t.Errorf("the permanent's intensity %d, want 1", n)
		}
		if n := g.IntensityForEffect(inHand.InstanceID); n != 1 {
			t.Errorf("the Cygnet in hand's intensity %d, want 1", n)
		}
		if n := g.IntensityForEffect(swan.InstanceID); n != 3 {
			t.Errorf("Radiant Swan in hand's intensity %d, want still 3", n)
		}
	})
	s1001Intensify(g, 2, onBoard)
	g.RunStateChecksForTest()
	effectstest.EnterCard(t, g, me.ID, game.Card{Name: "Bird", TypeLine: "Creature — Bird", Power: 1, Toughness: 1, Keywords: []string{"flying"}})
	effectstest.PassPriorityAroundTable(t, g)
	g.ReadSnapshot(func() {
		if n := g.IntensityForEffect(inHand.InstanceID); n != 1 {
			t.Errorf("a Radiant Swan permanent's trigger intensified the hand to %d", n)
		}
	})
}
