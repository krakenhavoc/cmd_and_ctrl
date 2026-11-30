package testsr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Rayami, First of the Fallen (#5458, seam exile-with-counter-keywords).

const rayamiTestOracle = "f196ae91-be5c-461b-a69f-aecb538923b4"

func TestRayamiIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(rayamiTestOracle)
	if !ok || spec.Name != "Rayami, First of the Fallen" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("Rayami: %+v %v", spec.Name, ok)
	}
}

// rayamiCreature pushes a nontoken creature with `keywords` for owner.
func rayamiCreature(g *game.Game, owner uuid.UUID, name string, keywords ...string) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: name, TypeLine: "Creature — Test", Power: 2, Toughness: 2,
		Owner: owner, Controller: owner, Keywords: keywords,
	})
}

// TestRayamiExilesADyingNontokenCreatureWithABloodCounter — CR 614.1a: any
// player's nontoken creature that would die (CR 700.4) is exiled with a
// blood counter instead; a token still dies.
func TestRayamiExilesADyingNontokenCreatureWithABloodCounter(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Rayami, First of the Fallen", "Legendary Creature — Vampire", rayamiTestOracle, 5, 4)
	theirs := rayamiCreature(g, opp.ID, "Their Bear")
	mine := rayamiCreature(g, me.ID, "My Bear")
	token := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Spirit", TypeLine: "Token Creature — Spirit", Power: 1, Toughness: 1,
		Owner: me.ID, Controller: me.ID,
	})
	for _, id := range []uuid.UUID{theirs, mine} {
		effectstest.B18Kill(t, g, id)
		if z := effectstest.B12ZoneOf(g, id); z != game.ZoneExile {
			t.Fatalf("a dying nontoken creature is in %s, want exile", z)
		}
		if n := effectstest.CounterCountInExile(g, id, "blood"); n != 1 {
			t.Errorf("blood counters on it: %d, want 1", n)
		}
	}
	effectstest.B18Kill(t, g, token)
	if g.Exile.Contains(token) {
		t.Error("a token was exiled with a blood counter")
	}
}

// TestRayamiHasTheListedKeywordsOfExiledCreatureCardsWithBloodCounters —
// the layer 6 static (CR 613.1f): flying and deathtouch from blood-counter
// cards, protection with its quality (CR 702.16a); nothing from a card
// without a blood counter, an unlisted keyword, or a noncreature card.
func TestRayamiHasTheListedKeywordsOfExiledCreatureCardsWithBloodCounters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	rayami := effectstest.B12Push(g, me.ID, "Rayami, First of the Fallen", "Legendary Creature — Vampire", rayamiTestOracle, 5, 4)
	protRed, ok := game.ProtectionTokens("Protection from red")
	if !ok || len(protRed) != 1 {
		t.Fatalf("protection token: %v %v", protRed, ok)
	}
	flyer := rayamiCreature(g, opp.ID, "Flyer", "flying", "defender")
	killer := rayamiCreature(g, me.ID, "Killer", "deathtouch")
	warded := rayamiCreature(g, opp.ID, "Warded", protRed[0])
	for _, kw := range []string{"flying", "deathtouch", protRed[0]} {
		if effectstest.HasEffectiveKeyword(t, g, rayami, kw) {
			t.Fatalf("Rayami has %s before anything died", kw)
		}
	}
	g.WithWriteLock(func() {
		// Exiled with flying and trample but no blood counter: nothing.
		g.Exile.PushTop(game.Card{InstanceID: uuid.New(), Name: "Plain Exile", TypeLine: "Creature — Bird",
			Owner: opp.ID, Controller: opp.ID, Keywords: []string{"trample"}})
		// A blood counter but not a creature card: nothing.
		g.Exile.PushTop(game.Card{InstanceID: uuid.New(), Name: "Relic", TypeLine: "Artifact",
			Owner: opp.ID, Controller: opp.ID, Keywords: []string{"vigilance"}, Counters: map[string]int{"blood": 1}})
	})
	for _, id := range []uuid.UUID{flyer, killer, warded} {
		effectstest.B18Kill(t, g, id)
	}
	g.RunStateChecksForTest()
	for _, kw := range []string{"flying", "deathtouch", protRed[0]} {
		if !effectstest.HasEffectiveKeyword(t, g, rayami, kw) {
			t.Errorf("Rayami lacks %s", kw)
		}
	}
	for _, kw := range []string{"defender", "trample", "vigilance"} {
		if effectstest.HasEffectiveKeyword(t, g, rayami, kw) {
			t.Errorf("Rayami has %s", kw)
		}
	}
	// The card leaves exile: the keyword goes with it.
	g.WithWriteLock(func() {
		if _, err := g.ReturnFromAnyZoneToHandForEffect(opp.ID, uuid.Nil, flyer); err != nil {
			t.Fatalf("return: %v", err)
		}
	})
	g.RunStateChecksForTest()
	if effectstest.HasEffectiveKeyword(t, g, rayami, "flying") {
		t.Error("Rayami kept flying after the card left exile")
	}
}

// TestRayamiItselfIsExiledWithABloodCounter — its own replacement applies to
// its own death.
func TestRayamiItselfIsExiledWithABloodCounter(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	rayami := effectstest.B12Push(g, me.ID, "Rayami, First of the Fallen", "Legendary Creature — Vampire", rayamiTestOracle, 5, 4)
	effectstest.B18Kill(t, g, rayami)
	if n := effectstest.CounterCountInExile(g, rayami, "blood"); n != 1 {
		t.Errorf("Rayami is in %s with %d blood counters, want exile with 1", effectstest.B12ZoneOf(g, rayami), n)
	}
}
