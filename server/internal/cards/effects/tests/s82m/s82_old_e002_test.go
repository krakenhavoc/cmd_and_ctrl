package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_e002_test.go — S82 gap batch e002 (#6479). Every test plays the
// real catalog entry through the engine.

const (
	oldE002Mentor  = "eebefab5-1a8f-40d1-989f-0267a101d39d"
	oldE002Tecton  = "2ffc69c3-04bf-4f28-8739-fffd13350300"
	oldE002Ring    = "27833a39-7a80-4cb4-9c57-88c4b323709a"
	oldE002Lotus   = "3424cd7f-4fe8-4ab5-8e24-fb2eb2478d1b"
	oldE002Citadel = "e6a4df4b-9670-4b20-b7df-120ded6206e3"
	oldE002BlackLo = "5089ec1a-f881-4d55-af14-5d996171203b"
)

func TestOldE002CardsAreRegisteredAndWhole(t *testing.T) {
	for oracle, name := range map[string]string{
		oldE002Mentor: "Calmwater Mentor", oldE002Tecton: "Tecton, Malignant Ruin", oldE002Ring: "Ring of Unity",
		oldE002Lotus: "Abyssal Lotus", oldE002Citadel: "Shimmering Citadel",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestOldE002CalmwaterMentorFindsOnlySmallCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	small1 := effectstest.PushLibraryCardForTest(me, game.Card{Name: "Small One", TypeLine: "Creature — Bear", Power: 1, Toughness: 1})
	small2 := effectstest.PushLibraryCardForTest(me, game.Card{Name: "Small Two", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	big := effectstest.PushLibraryCardForTest(me, game.Card{Name: "Big", TypeLine: "Creature — Giant", Power: 4, Toughness: 4})
	spell := effectstest.PushLibraryCardForTest(me, game.Card{Name: "Spell", TypeLine: "Sorcery"})
	id := effectstest.EnterFromHand(t, g, me.ID, "Calmwater Mentor", "Creature — Seal Monk", oldE002Mentor)
	if effectstest.TriggerOnStack(g, id) == nil {
		t.Fatal("no enters trigger on the stack")
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.TakeSearchPrompts(t, g)
	for _, c := range []uuid.UUID{small1, small2} {
		if !me.Hand.Contains(c) {
			t.Errorf("a creature with power 2 or less was not found")
		}
	}
	for _, c := range []uuid.UUID{big, spell} {
		if me.Hand.Contains(c) {
			t.Error("a card that is not a creature with power 2 or less was found")
		}
	}
}

func TestOldE002TectonCostsLessPerPermanentCardInYourGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	for i := 0; i < 6; i++ {
		effectstest.PushGraveyardPermanent(me, "Dead Bear", "Creature — Bear", "{1}")
	}
	effectstest.GraveyardCardOf(g, me, "Spell", "Instant", "{R}", "") // not a permanent card
	effectstest.B06AddMana(me, "B")
	if _, err := effectstest.CastFromHandErr(g, me, "Tecton, Malignant Ruin", "Legendary Creature — Elemental Kraken", "{6}{B}{B}", oldE002Tecton,
		game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("one mana cast a spell that costs {B}{B} with six permanent cards in the graveyard")
	}
	effectstest.B06AddMana(me, "B")
	if _, err := effectstest.CastFromHandErr(g, me, "Tecton, Malignant Ruin", "Legendary Creature — Elemental Kraken", "{6}{B}{B}", oldE002Tecton,
		game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("{B}{B} should pay for it: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	id := effectstest.BattlefieldIDNamed(g, me.ID, "Tecton, Malignant Ruin")
	effectstest.AssertKeywords(t, g, id, "menace", "deathtouch")
}

func TestOldE002TectonDrawsWhenYouSacrificeAnotherPermanent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Tecton, Malignant Ruin", "Legendary Creature — Elemental Kraken", oldE002Tecton, false)
	lotus := effectstest.PushCatalogPermanent(g, me.ID, "Black Lotus", "Artifact", oldE002BlackLo, false)
	before := me.Hand.Size()
	if err := g.ActivateManaAbility(me.ID, lotus, 0, game.ManaAbilityParams{Colors: []string{"G"}}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size() - before; got != 1 {
		t.Errorf("drew %d cards for sacrificing another permanent, want 1", got)
	}
}

func TestOldE002RingOfUnityGivesEveryArtifactAManaAbility(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	ring := effectstest.PushCatalogPermanent(g, me.ID, "Ring of Unity", "Artifact", oldE002Ring, false)
	rock := effectstest.PushCatalogPermanent(g, me.ID, "Plain Rock", "Artifact", "", false)
	theirs := effectstest.PushCatalogPermanent(g, g.Seats[1].ID, "Their Rock", "Artifact", "", false)
	for _, id := range []uuid.UUID{ring, rock} {
		before := me.ManaPool.CountColor("C")
		if err := g.ActivateManaAbility(me.ID, id, 0, game.ManaAbilityParams{}); err != nil {
			t.Fatalf("artifact refused the granted ability: %v", err)
		}
		if got := me.ManaPool.CountColor("C") - before; got != 2 {
			t.Errorf("added %d {C}, want 2", got)
		}
	}
	if err := g.ActivateManaAbility(g.Seats[1].ID, theirs, 0, game.ManaAbilityParams{}); err == nil {
		t.Error("an opponent's artifact got the ability")
	}
}

func TestOldE002AbyssalLotusEntersTappedAndNeedsEightPermanentCards(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	id := effectstest.EnterFromHand(t, g, me.ID, "Abyssal Lotus", "Artifact", oldE002Lotus)
	if c, ok := effectstest.BattlefieldCard(g, id); !ok || !c.Tapped {
		t.Fatal("it did not enter tapped")
	}
	lotus := effectstest.PushCatalogPermanent(g, me.ID, "Abyssal Lotus", "Artifact", oldE002Lotus, false)
	for i := 0; i < 7; i++ {
		effectstest.PushGraveyardPermanent(me, "Dead Bear", "Creature — Bear", "{1}")
	}
	if err := g.ActivateManaAbility(me.ID, lotus, 0, game.ManaAbilityParams{Colors: []string{"G"}}); err == nil {
		t.Fatal("it was activated with seven permanent cards in the graveyard")
	}
	effectstest.PushGraveyardPermanent(me, "Dead Bear", "Creature — Bear", "{1}")
	if err := g.ActivateManaAbility(me.ID, lotus, 0, game.ManaAbilityParams{Colors: []string{"G"}}); err != nil {
		t.Fatalf("eight permanent cards: %v", err)
	}
	if got := me.ManaPool.CountColor("G"); got != 3 {
		t.Errorf("%d {G}, want 3", got)
	}
	if _, ok := effectstest.BattlefieldCard(g, lotus); ok {
		t.Error("the Lotus was not exiled")
	}
	if !g.Exile.Contains(lotus) {
		t.Error("the Lotus is not in exile")
	}
}

func TestOldE002ShimmeringCitadelExhaustDrawsGainsAndCounts(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	land := effectstest.PushCatalogPermanent(g, me.ID, "Shimmering Citadel", "Land", oldE002Citadel, false)
	for i := 0; i < 4; i++ {
		me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Filler", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
	}
	life, hand := me.Life, me.Hand.Size()
	effectstest.B06AddMana(me, "W", "U", "C", "C", "C")
	effectstest.P7Activate(t, g, me, land, 0, game.ActivateAbilityParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size()-hand != 2 || me.Life-life != 1 {
		t.Errorf("drew %d and gained %d, want 2 and 1", me.Hand.Size()-hand, me.Life-life)
	}
	if n := effectstest.Pr8Counters(g, land, "depletion"); n != 1 {
		t.Errorf("%d depletion counters, want 1", n)
	}
	// Exhaust: once only, even after it untaps.
	effectstest.UntapForTest(g, land)
	effectstest.B06AddMana(me, "W", "U", "C", "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, land, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("the exhaust ability was activated a second time")
	}
}
