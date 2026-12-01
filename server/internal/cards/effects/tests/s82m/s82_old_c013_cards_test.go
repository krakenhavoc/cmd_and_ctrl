package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_c013_cards_test.go — S82 gap batch c013 (#5553): Commander 2014 and
// Onslaught morphs. Every test plays the real catalog entry through the engine.

const (
	c013BrineElemental = "0e7b02fd-f2a3-493c-939b-ff9bca337774"
	c013Epochrasite    = "54e2d2ff-51d2-48a5-ab2e-7d9de8c78b7e"
	c013FoolsDemise    = "d719b761-a35d-4cec-b3fe-f0fc64278677"
	c013Sweepers       = "853ef032-a2f7-4e6b-a210-03e96855d062"
	c013Mobilization   = "6b8119e9-a9a9-4349-be32-adcb84b8eb79"
	c013Pentavus       = "1c0d4f28-2494-45b0-acb8-921fee602c01"
	c013Survivor       = "10a64ae9-919f-4c04-8c8a-cce12554502c"
	c013Parasite       = "0f5da28f-b97c-45d5-87d4-b8ba8638ca8f"
	c013Silklash       = "2d0c73da-ed8c-44fc-abd9-7c344b1f890d"
)

func TestS82OldC013EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		c013BrineElemental: "Brine Elemental", c013Epochrasite: "Epochrasite", c013FoolsDemise: "Fool's Demise",
		c013Sweepers: "Hoverguard Sweepers", c013Mobilization: "Mobilization", c013Pentavus: "Pentavus",
		c013Survivor: "Riptide Survivor", c013Parasite: "Shaper Parasite", c013Silklash: "Silklash Spider",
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

func TestS82OldC013MorphCostsAreThePrintedOnes(t *testing.T) {
	for _, tc := range []struct{ name, oracle, cost string }{
		{"Brine Elemental", c013BrineElemental, "{5}{U}{U}"},
		{"Riptide Survivor", c013Survivor, "{1}{U}{U}"},
		{"Shaper Parasite", c013Parasite, "{2}{U}"},
	} {
		ac := game.AlternativeCostByKey(tc.oracle, "morph")
		if ac == nil || ac.FaceDown == nil || ac.FaceDown.FaceUpCost != tc.cost || ac.ManaCost != effects.MorphCastCost {
			t.Errorf("%s: morph %+v, want face-up %s", tc.name, ac, tc.cost)
		}
	}
}

func c013CastFaceDown(t *testing.T, g *game.Game, name, typeLine, oracle string) uuid.UUID {
	t.Helper()
	id := effectstest.CastWithAltCost(t, g, name, typeLine, oracle, "morph")
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.FindCardAnywhere(t, g, id); !c.FaceDownIsPermanent() {
		t.Fatalf("%s did not enter face down", name)
	}
	return id
}

func c013TurnUp(t *testing.T, g *game.Game, id uuid.UUID, mana ...string) {
	t.Helper()
	p := g.Seats[g.Turn.ActiveSeat]
	g.WithWriteLock(func() { p.ManaPool.AddMana(effectstest.ManaTokens(mana...)...) })
	if err := g.PerformSpecialAction(p.ID, id, game.SpecialActionTurnFaceUp, game.SpecialActionParams{Strict: true}); err != nil {
		t.Fatalf("turn face up: %v", err)
	}
}

func TestS82OldC013BrineElementalMakesEachOpponentSkipTheirNextUntapStep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	var oppLands []uuid.UUID
	for _, p := range g.Seats {
		if p.ID != me.ID {
			oppLands = append(oppLands, effectstest.PushLandFor(g, p.ID, "Island", "Basic Land — Island"))
		}
	}
	mine := effectstest.PushLandFor(g, me.ID, "Island", "Basic Land — Island")
	id := c013CastFaceDown(t, g, "Brine Elemental", "Creature — Elemental", c013BrineElemental)
	c013TurnUp(t, g, id, "U", "U", "C", "C", "C", "C", "C")
	effectstest.PassPriorityAroundTable(t, g)
	for _, l := range append(oppLands, mine) {
		if err := g.TapTargetForEffect(l); err != nil {
			t.Fatalf("tap: %v", err)
		}
	}
	// Run a full round: every opponent's land stays tapped through their
	// next untap step, mine untaps on mine.
	effectstest.AdvanceToMainOf(t, g, 1)
	if !effectstest.PermanentTapped(g, oppLands[0]) {
		t.Error("the first opponent untapped although they skip their next untap step")
	}
}

func TestS82OldC013HoverguardSweepersBouncesUpToTwoCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	a := effectstest.B12Creature(g, opp.ID, "Bear A", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, me.ID, "Bear B", "Creature — Bear", 2, 2)
	c := effectstest.B12Creature(g, opp.ID, "Bear C", "Creature — Bear", 2, 2)
	effectstest.B12PlayFromHand(t, g, "Hoverguard Sweepers", "Creature — Drone", c013Sweepers, game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerFirstPickTarget(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	n := 0
	for _, id := range []uuid.UUID{a, b, c} {
		if !g.Battlefield.Contains(id) {
			n++
		}
	}
	if n == 0 || n > 2 {
		t.Errorf("%d creatures were returned, want between 1 and 2", n)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, effectstest.FindBattlefieldByName(g, "Hoverguard Sweepers"), "flying") {
		t.Error("no flying")
	}
}

func TestS82OldC013SilklashSpiderHitsOnlyFlyersForX(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	spider := effectstest.B12Push(g, me.ID, "Silklash Spider", "Creature — Spider", c013Silklash, 2, 7)
	if !effectstest.HasKeywordOnBattlefield(t, g, spider, "reach") {
		t.Error("no reach")
	}
	bird := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Bird", TypeLine: "Creature — Bird",
		Power: 1, Toughness: 9, Keywords: []string{"flying"}, Owner: opp.ID, Controller: opp.ID})
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 9)
	effectstest.FillPoolColored(me, "G", 2)
	effectstest.FillPool(me, 3)
	effectstest.Pr7Activate(t, g, me.ID, spider, 0, game.ActivateAbilityParams{XValue: 3})
	if got := effectstest.DamageMarkedOn(g, bird); got != 3 {
		t.Errorf("the flyer took %d, want 3", got)
	}
	if got := effectstest.DamageMarkedOn(g, bear); got != 0 {
		t.Errorf("the ground creature took %d, want 0", got)
	}
	if got := effectstest.DamageMarkedOn(g, spider); got != 0 {
		t.Errorf("the Spider took %d, want 0", got)
	}
}

func TestS82OldC013MobilizationGivesSoldiersVigilanceAndMakesSoldiers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	mob := effectstest.PushCatalogPermanent(g, me.ID, "Mobilization", "Enchantment", c013Mobilization, false)
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Human Soldier", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Human Soldier", 2, 2)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	for _, id := range []uuid.UUID{mine, theirs} {
		if !effectstest.HasEffectiveKeyword(t, g, id, "vigilance") {
			t.Errorf("Soldier %s has no vigilance", id)
		}
	}
	if effectstest.HasEffectiveKeyword(t, g, bear, "vigilance") {
		t.Error("a Bear has vigilance")
	}
	effectstest.FillPoolColored(me, "W", 1)
	effectstest.FillPool(me, 2)
	effectstest.Pr7Activate(t, g, me.ID, mob, 0, game.ActivateAbilityParams{})
	tok := effectstest.BattlefieldTokenNamed(t, g, "Soldier")
	if p, tough := effectstest.PtOf(t, g, tok.InstanceID); p != 1 || tough != 1 {
		t.Errorf("token is %d/%d, want 1/1", p, tough)
	}
	if !effectstest.HasEffectiveKeyword(t, g, tok.InstanceID, "vigilance") {
		t.Error("the new Soldier token has no vigilance")
	}
}

func TestS82OldC013PentavusMakesAndEatsPentavites(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	id := effectstest.B12PlayFromHand(t, g, "Pentavus", "Artifact Creature — Construct", c013Pentavus, game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.B12Counter(t, g, id, game.CounterPlusOne); got != 5 {
		t.Fatalf("enters with %d counters, want 5", got)
	}
	effectstest.FillPool(me, 2)
	effectstest.Pr7Activate(t, g, me.ID, id, 0, game.ActivateAbilityParams{})
	if got := effectstest.B12Counter(t, g, id, game.CounterPlusOne); got != 4 {
		t.Errorf("after making a Pentavite: %d counters, want 4", got)
	}
	tok := effectstest.BattlefieldTokenNamed(t, g, "Pentavite")
	if !effectstest.HasKeywordOnBattlefield(t, g, tok.InstanceID, "flying") {
		t.Error("the Pentavite has no flying")
	}
	effectstest.FillPool(me, 2)
	effectstest.Pr7Activate(t, g, me.ID, id, 1, game.ActivateAbilityParams{SacrificeIDs: []uuid.UUID{tok.InstanceID}})
	if g.Battlefield.Contains(tok.InstanceID) {
		t.Error("the Pentavite was not sacrificed")
	}
	if got := effectstest.B12Counter(t, g, id, game.CounterPlusOne); got != 5 {
		t.Errorf("after eating a Pentavite: %d counters, want 5", got)
	}
	// Nothing to sacrifice: refused.
	if err := g.ActivateCatalogAbility(me.ID, id, 1, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("activated the sacrifice with no Pentavite")
	}
}

func TestS82OldC013RiptideSurvivorDiscardsTwoThenDrawsThree(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	id := c013CastFaceDown(t, g, "Riptide Survivor", "Creature — Human Wizard", c013Survivor)
	a := effectstest.PushCatalogHandCard(me, "Card A", "Sorcery", "")
	b := effectstest.PushCatalogHandCard(me, "Card B", "Sorcery", "")
	handBefore := len(me.Hand.Cards)
	c013TurnUp(t, g, id, "U", "U", "C")
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, a, b)
	effectstest.PassPriorityAroundTable(t, g)
	if want := handBefore - 2 + 3; len(me.Hand.Cards) != want {
		t.Errorf("hand is %d, want %d", len(me.Hand.Cards), want)
	}
	if effectstest.B12ZoneOf(g, a) != game.ZoneGraveyard || effectstest.B12ZoneOf(g, b) != game.ZoneGraveyard {
		t.Error("the chosen cards were not discarded")
	}
}

func TestS82OldC013ShaperParasiteShrinksOrGrowsTheTarget(t *testing.T) {
	for _, tc := range []struct {
		yes          bool
		wantP, wantT int
	}{{true, 4, 1}, {false, 0, 5}} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
		bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 3)
		id := c013CastFaceDown(t, g, "Shaper Parasite", "Creature — Illusion", c013Parasite)
		c013TurnUp(t, g, id, "U", "C", "C")
		effectstest.AnswerFirstPickTarget(t, g)
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerConfirmFor(t, g, me, tc.yes)
		effectstest.PassPriorityAroundTable(t, g)
		if p, tough := effectstest.PtOf(t, g, bear); p != tc.wantP || tough != tc.wantT {
			t.Errorf("yes=%v: Bear is %d/%d, want %d/%d", tc.yes, p, tough, tc.wantP, tc.wantT)
		}
	}
}

func TestS82OldC013FoolsDemiseReturnsTheCreatureToYouAndItselfToHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Bear", 2, 2)
	aura := effectstest.B12PlayFromHand(t, g, "Fool's Demise", "Enchantment — Aura", c013FoolsDemise,
		game.CastSpellParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: victim}}})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.KillCreature(t, g, opp.ID, victim)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerAnyTriggerOrderPrompt(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	c, ok := effectstest.BattlefieldCard(g, victim)
	if !ok || c.Controller != me.ID {
		t.Errorf("the creature did not return under my control (on battlefield %v, controller %v)", ok, c.Controller)
	}
	if !effectstest.HandHasID(me, aura) {
		t.Error("the Aura did not return to its owner's hand")
	}
}

func TestS82OldC013EpochrasiteCountersAndSuspendOnDeath(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	// Cast from hand: no counters.
	hand := effectstest.B12PlayFromHand(t, g, "Epochrasite", "Artifact Creature — Construct", c013Epochrasite, game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.B12Counter(t, g, hand, game.CounterPlusOne); got != 0 {
		t.Errorf("cast from hand: %d counters, want 0", got)
	}
	// Entering from a graveyard: three counters.
	gy := effectstest.PushGraveyardCardTyped(me, "Epochrasite", "Artifact Creature — Construct")
	g.WithWriteLock(func() {
		for i := range me.Graveyard.Cards {
			if me.Graveyard.Cards[i].InstanceID == gy {
				me.Graveyard.Cards[i].OracleID = c013Epochrasite
				me.Graveyard.Cards[i].Power, me.Graveyard.Cards[i].Toughness = 1, 1
			}
		}
	})
	if _, err := g.ReturnToBattlefieldForEffect(gy, me.ID, false); err != nil {
		t.Fatalf("return: %v", err)
	}
	if got := effectstest.B12Counter(t, g, gy, game.CounterPlusOne); got != 3 {
		t.Errorf("entered from the graveyard: %d counters, want 3", got)
	}
	// Dying: exiled with three time counters and suspend.
	effectstest.KillCreature(t, g, me.ID, hand)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.GsExiled(g, hand)
	if c == nil {
		t.Fatal("it was not exiled")
	}
	if c.Counters[game.CounterTime] != 3 || !c.SuspendGranted {
		t.Errorf("exiled with %d time counters, suspend %v; want 3 and true", c.Counters[game.CounterTime], c.SuspendGranted)
	}
}
