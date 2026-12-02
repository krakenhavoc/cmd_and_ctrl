package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d012_test.go — Odyssey, gap batch d012 (#5613, S82).

const (
	d012Chamber     = "010e0d5c-e751-4f67-b305-8a598cc1f0de"
	d012Chlorophant = "ad80d9a8-187f-4ecf-94be-e23ac3a57179"
	d012Cognivore   = "8b4aae48-be01-4b42-8d32-45071650da03"
	d012Confessor   = "b78973fa-a4cb-4927-8a75-6b1c963c1c0c"
	d012Centaur     = "d13a9cb1-1c76-4ac1-80d8-3c471753a588"
	d012Monstrosity = "16e03598-30bf-4b6c-9b88-36c3c5c010dd"
	d012Soil        = "3a58d68c-7683-4543-a929-8ef12641a564"
	d012DeepRecon   = "a823e880-3d5f-4186-a7da-e710a7db583c"
	d012Shield      = "e03b553a-3d0d-453e-ad3e-f7d4b9fb2624"
	d012Deluge      = "cd271e61-0135-484f-ae02-5aaca57c1124"
	// Develop's Earthbind, used as a spell that targets.
	d012Earthbind = "e8e35b49-8cfb-4fb5-89aa-8050f15b11bf"
)

func TestOldD012CardsAreRegisteredFull(t *testing.T) {
	for name, oracle := range map[string]string{
		"Chamber of Manipulation": d012Chamber, "Chlorophant": d012Chlorophant, "Cognivore": d012Cognivore,
		"Confessor": d012Confessor, "Crashing Centaur": d012Centaur, "Cursed Monstrosity": d012Monstrosity,
		"Decaying Soil": d012Soil, "Deep Reconnaissance": d012DeepRecon, "Delaying Shield": d012Shield,
		"Deluge": d012Deluge,
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered as %q, %v, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestOldD012ChamberOfManipulationStealsUntilEndOfTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	land := effectstest.B12Permanent(g, me.ID, "Island", "Basic Land — Island")
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.Enchant(t, g, "Chamber of Manipulation", d012Chamber, land)
	effectstest.AdvanceToMain(t, g)
	card := effectstest.HandCardOf(g, me, "Fodder", "Sorcery", "{1}", "")
	if err := g.ActivateCatalogAbility(me.ID, land, 0, game.ActivateAbilityParams{DiscardIDs: []uuid.UUID{card}, Targets: effectstest.CardTarget(bear)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.LayeredCard(t, g, bear); c.Controller != me.ID {
		t.Errorf("controller %v, want me", c.Controller)
	}
	if !me.Graveyard.Contains(card) {
		t.Error("the discard is a cost")
	}
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	if c := effectstest.LayeredCard(t, g, bear); c.Controller != opp.ID {
		t.Errorf("after the turn the creature goes home, controller %v", c.Controller)
	}
}

func TestOldD012ChlorophantCountersEachUpkeepAndTwiceAtThreshold(t *testing.T) {
	for _, tc := range []struct{ graveyard, want int }{{0, 1}, {7, 2}} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.AcGraveyardCards(me, tc.graveyard)
		c := effectstest.B12Push(g, me.ID, "Chlorophant", "Creature — Elemental", d012Chlorophant, 1, 1)
		for i := 0; i < 400 && effectstest.PendingOfKind(g, game.PendingChoiceTriggerPrompt) == nil && effectstest.PendingOfKind(g, game.PendingChoiceTriggerOrder) == nil; i++ {
			if _, err := g.AdvanceStep(); err != nil {
				t.Fatalf("AdvanceStep: %v", err)
			}
		}
		if effectstest.PendingOfKind(g, game.PendingChoiceTriggerOrder) != nil {
			effectstest.AnswerAnyTriggerOrderPrompt(t, g, me.ID)
		}
		for i := 0; i < tc.want; i++ {
			effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if got := effectstest.Pr7Counters(g, c); got != tc.want {
			t.Errorf("%d cards: %d counters, want %d", tc.graveyard, got, tc.want)
		}
	}
}

func TestOldD012CognivoreCountsInstantsInAllGraveyards(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	c := effectstest.B12Push(g, me.ID, "Cognivore", "Creature — Lhurgoyf", d012Cognivore, 0, 0)
	for _, p := range []*game.Player{me, opp, opp} {
		p.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Zap", TypeLine: "Instant", Owner: p.ID, Controller: p.ID})
	}
	me.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Not", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
	effectstest.Settle(t, g)
	if p, tough := effectstest.Mrd2Size(t, g, c); p != 3 || tough != 3 {
		t.Errorf("Cognivore is %d/%d, want 3/3", p, tough)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, c, "flying") {
		t.Error("flying")
	}
}

func TestOldD012ConfessorGainsLifeWhenAnyPlayerDiscards(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Confessor", "Creature — Human Cleric", d012Confessor, 1, 1)
	life := me.Life
	effectstest.DrcDiscard(t, g, opp, "Pitched", "Sorcery")
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+1 {
		t.Errorf("life %d, want %d", me.Life, life+1)
	}
}

func TestOldD012CrashingCentaurThresholdAndTrample(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AcGraveyardCards(me, 7)
	c := effectstest.B12Push(g, me.ID, "Crashing Centaur", "Creature — Centaur", d012Centaur, 3, 4)
	if p, tough := effectstest.Mrd2Size(t, g, c); p != 5 || tough != 6 {
		t.Errorf("at threshold %d/%d, want 5/6", p, tough)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, c, "shroud") {
		t.Error("shroud at threshold")
	}
	effectstest.AdvanceToMain(t, g)
	card := effectstest.HandCardOf(g, me, "Fodder", "Sorcery", "{1}", "")
	effectstest.FloatMana(t, g, me, "{G}")
	if err := g.ActivateCatalogAbility(me.ID, c, 0, game.ActivateAbilityParams{DiscardIDs: []uuid.UUID{card}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HasKeywordOnBattlefield(t, g, c, "trample") {
		t.Error("trample until end of turn")
	}
}

func TestOldD012CrashingCentaurIsPlainBelowThreshold(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AcGraveyardCards(me, 6)
	c := effectstest.B12Push(g, me.ID, "Crashing Centaur", "Creature — Centaur", d012Centaur, 3, 4)
	if p, tough := effectstest.Mrd2Size(t, g, c); p != 3 || tough != 4 {
		t.Errorf("below threshold %d/%d, want 3/4", p, tough)
	}
	if effectstest.HasKeywordOnBattlefield(t, g, c, "shroud") {
		t.Error("no shroud below threshold")
	}
}

func TestOldD012CursedMonstrosityIsSacrificedUnlessAYouDiscardALand(t *testing.T) {
	for _, discard := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		m := effectstest.B12Push(g, me.ID, "Cursed Monstrosity", "Creature — Horror", d012Monstrosity, 4, 3)
		land := effectstest.HandCardOf(g, me, "Forest", "Basic Land — Forest", "", "")
		effectstest.Enchant(t, g, "Earthbind", d012Earthbind, m)
		c := effectstest.PendingOfKind(g, game.PendingChoicePayUnless)
		if c == nil {
			t.Fatal("not asked")
		}
		var ids []uuid.UUID
		if discard {
			ids = []uuid.UUID{land}
		}
		if err := g.ResolvePayUnlessWithCards(c.ID, me.ID, discard, ids); err != nil {
			t.Fatalf("answer: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		_, alive := effectstest.BattlefieldCard(g, m)
		if alive != discard {
			t.Errorf("discard=%v: on battlefield %v", discard, alive)
		}
		if discard && !me.Graveyard.Contains(land) {
			t.Error("the land card was discarded")
		}
	}
}

func TestOldD012DecayingSoilExilesAtUpkeepAndReturnsAtThreshold(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AcGraveyardCards(me, 8)
	effectstest.PushCatalogPermanent(g, me.ID, "Decaying Soil", "Enchantment", d012Soil, false)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	effectstest.SacrificeNow(t, g, me.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.FloatMana(t, g, me, "{C}")
	effectstest.AnswerPayUnless(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HandHasID(me, bear) {
		t.Error("the Bear returns to hand after paying {1}")
	}
}

func TestOldD012DecayingSoilDoesNothingBelowThreshold(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AcGraveyardCards(me, 3)
	effectstest.PushCatalogPermanent(g, me.ID, "Decaying Soil", "Enchantment", d012Soil, false)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	effectstest.SacrificeNow(t, g, me.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.HandHasID(me, bear) || effectstest.PendingOfKind(g, game.PendingChoicePayUnless) != nil {
		t.Error("no return below threshold")
	}
}

func TestOldD012DeepReconnaissanceFetchesATappedBasic(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	forest := effectstest.StapleLibraryCard(me, "Forest", "Basic Land — Forest")
	effectstest.CastCatalogSpell(t, g, "Deep Reconnaissance", "Sorcery", d012DeepRecon, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.SearchChoiceFor(g, me.ID) == nil {
		t.Fatal("no search prompt")
	}
	effectstest.AnswerSearchByID(t, g, me.ID, forest)
	c, ok := effectstest.BattlefieldCard(g, forest)
	if !ok || !c.Tapped {
		t.Errorf("the basic should be on the battlefield tapped: on %v, tapped %v", ok, c.Tapped)
	}
	spec, _ := effects.Lookup(d012DeepRecon)
	if len(spec.AlternativeCosts) != 1 || spec.AlternativeCosts[0].ManaCost != "{4}{G}" {
		t.Error("flashback {4}{G}")
	}
}

func TestOldD012DelayingShieldTurnsDamageIntoCountersAndCharges(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	shield := effectstest.PushCatalogPermanent(g, me.ID, "Delaying Shield", "Enchantment", d012Shield, false)
	life := me.Life
	effectstest.Pr7Hit(t, g, shield, me.ID, 3)
	if me.Life != life {
		t.Fatalf("damage was dealt: life %d, want %d", me.Life, life)
	}
	if got := effectstest.Pr8Counters(g, shield, "delay"); got != 3 {
		t.Fatalf("%d delay counters, want 3", got)
	}
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	// Three counters: pay for the first, decline the other two.
	for i, pay := range []bool{true, false, false} {
		effectstest.FloatMana(t, g, me, "{W}{C}")
		if effectstest.AnswerPayUnless(t, g, me.ID, pay) == nil {
			t.Fatalf("payment %d was not asked", i)
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	if got := effectstest.Pr8Counters(g, shield, "delay"); got != 0 {
		t.Errorf("%d delay counters remain, want 0", got)
	}
	if me.Life != life-2 {
		t.Errorf("life %d, want %d (two unpaid counters)", me.Life, life-2)
	}
}

func TestOldD012DelugeTapsCreaturesWithoutFlying(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
	bird := effectstest.Pr7bCreature(g, opp.ID, "Bird", 1, "", nil, "flying")
	effectstest.CastCatalogSpell(t, g, "Deluge", "Instant", d012Deluge, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.AlliTapped(t, g, bear) || !effectstest.AlliTapped(t, g, mine) {
		t.Error("creatures without flying are tapped")
	}
	if effectstest.AlliTapped(t, g, bird) {
		t.Error("the flier stays untapped")
	}
}
