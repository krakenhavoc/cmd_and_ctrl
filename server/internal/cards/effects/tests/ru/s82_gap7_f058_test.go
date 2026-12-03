package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f058_test.go — Unknown Event, S82 gap7 batch f058 (#6479).

const (
	f058Frie       = "b8932dad-c6ac-4864-9f5d-3bce2e375af9"
	f058Wolf       = "dec4cf13-8ac9-4eda-adae-f851b01180fe"
	f058Gerrard    = "230190e0-806d-42f8-b1da-977b796c87a9"
	f058Gingerbeh  = "e153174a-8b71-4fb4-8dc8-2495cf2624be"
	f058DragonKin  = "d7431781-a9ba-4c1e-8aca-e30b6efe04e3"
	f058Savant     = "36699e88-1d54-416c-a478-28c80b938bc1"
	f058Honk       = "f1eb4732-2d96-4398-bc0e-0560b4e3ea3a"
	f058Cryologist = "be3038ff-b39e-4d2e-97ee-85de074ccfd3"
)

func TestF058EveryBuiltCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f058Frie: "Frie, Displaced in Time", f058Wolf: "Garruk's Lost Wolf", f058Wolf + "#1": "Hey, Has Anyone Seen Garruk?",
		f058Gerrard: "Gerrard and Hanna", f058Gingerbeh: "Gingerbehemoth", f058DragonKin: "Glorious Dragon-Kin",
		f058Savant: "Goblin Savant", f058Honk: "HONK!",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered=%v name=%q completeness=%s caveats=%v", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func f058Cast(t *testing.T, g *game.Game, p *game.Player, c game.Card, params game.CastSpellParams) uuid.UUID {
	t.Helper()
	c.InstanceID = uuid.New()
	c.Owner, c.Controller = p.ID, p.ID
	g.WithWriteLock(func() { p.Hand.PushTop(c) })
	if err := g.CastSpell(p.ID, c.InstanceID, params); err != nil {
		t.Fatalf("cast %s: %v", c.Name, err)
	}
	return c.InstanceID
}

func TestF058FrieSuspendsAWarpedCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	effectstest.B12Push(g, me.ID, "Frie, Displaced in Time", "Legendary Creature — Human Citizen", f058Frie, 3, 3)
	giant := effectstest.B12Creature(g, opp.ID, "Their Giant", "Creature — Giant", 4, 4)
	cryo := effectstest.AvB1Cast(t, g, me, game.Card{Name: "Sinister Cryologist", TypeLine: "Creature — Jellyfish Wizard", ManaCost: "{2}{U}",
		OracleID: f058Cryologist, Power: 2, Toughness: 3}, game.CastSpellParams{AlternativeCost: "warp"})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PickIfAsked(t, g, me.ID, giant)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceThroughEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(cryo) {
		t.Fatal("the warped Cryologist was not exiled at the end step")
	}
	var c game.Card
	for _, x := range g.Exile.Cards {
		if x.InstanceID == cryo {
			c = x
		}
	}
	if got := c.Counters[game.CounterTime]; got != 3 {
		t.Errorf("time counters on the warped card = %d, want 3", got)
	}
	if !game.CardHasSuspend(c) {
		t.Error("the warped card did not gain suspend")
	}
}

func TestF058LostWolfGivesAHuntsmanRole(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.B10AddMana(me, "G", "C", "C", "C")
	f058Cast(t, g, me, game.Card{Name: "Garruk's Lost Wolf", TypeLine: "Creature — Wolf", ManaCost: "{3}{G}", OracleID: f058Wolf, Power: 2, Toughness: 2}, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PickTriggerTarget(t, g, me.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if p, tough := effectstest.EffectivePower(t, g, bear), effectstest.EffectiveToughness(t, g, bear); p != 3 || tough != 3 {
		t.Errorf("the enchanted Bear is %d/%d, want 3/3", p, tough)
	}
	found := false
	for _, c := range g.Battlefield.Cards {
		if c.HasSubtype("Role") && c.Name == "Huntsman Role" && c.Controller == me.ID {
			found = true
		}
	}
	if !found {
		t.Fatal("no Huntsman Role token")
	}
	before := effectstest.PoolSize(g, me.ID)
	if err := g.ActivateManaAbility(me.ID, bear, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("the Bear could not tap for mana: %v", err)
	}
	if got := effectstest.PoolSize(g, me.ID) - before; got != 1 {
		t.Errorf("mana from the Bear = %d, want 1", got)
	}
}

func TestF058HeyHasAnyoneSeenGarrukMillsFourAndReturnsACreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	top := func(name, typeLine string) uuid.UUID {
		return effectstest.P8LibraryTop(g, me, game.Card{Name: name, TypeLine: typeLine, Owner: me.ID, Controller: me.ID})
	}
	top("Deep Bear", "Creature — Bear")
	top("Filler", "Land")
	top("Filler", "Sorcery")
	creature := top("Milled Bear", "Creature — Bear")
	effectstest.B10AddMana(me, "G", "C")
	card := game.Card{Name: "Garruk's Lost Wolf", TypeLine: "Creature — Wolf // Sorcery — Adventure", OracleID: f058Wolf, Layout: game.LayoutAdventure, Owner: me.ID, Controller: me.ID, InstanceID: uuid.New(),
		Faces: []game.Face{
			{Name: "Garruk's Lost Wolf", TypeLine: "Creature — Wolf", ManaCost: "{3}{G}", Power: 2, Toughness: 2},
			{Name: "Hey, Has Anyone Seen Garruk?", TypeLine: "Sorcery — Adventure", ManaCost: "{1}{G}"},
		}}
	card.SettleImported()
	me.Hand.PushTop(card)
	if err := g.CastSpell(me.ID, card.InstanceID, game.CastSpellParams{Strict: true, Face: 1}); err != nil {
		t.Fatalf("cast the Adventure: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.PendingOfKind(g, game.PendingChoiceChooseCards)
	if c == nil {
		t.Fatalf("no card pick after the mill; graveyard=%d", me.Graveyard.Size())
	}
	if err := g.ResolveChooseCards(c.ID, me.ID, []uuid.UUID{creature}); err != nil {
		t.Fatalf("ResolveChooseCards: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(creature) {
		t.Error("the chosen milled creature did not return to hand")
	}
	if got := me.Graveyard.Size(); got != 3 {
		t.Errorf("graveyard = %d, want 3 (four milled, one returned)", got)
	}
}

func f058GerrardAttack(t *testing.T, g *game.Game, me, opp *game.Player, mode int) {
	t.Helper()
	gh := effectstest.B12Push(g, me.ID, "Gerrard and Hanna", "Legendary Creature — Human Soldier Artificer", f058Gerrard, 3, 4)
	effectstest.DeclareAttack(t, g, opp.ID, gh)
	pick := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceModePick, me.ID)
	if pick == nil {
		t.Fatal("no mode prompt for Gerrard and Hanna's attack trigger")
	}
	if err := g.ResolveModePick(pick.ID, me.ID, []int{mode}); err != nil {
		t.Fatalf("ResolveModePick: %v", err)
	}
}

func TestF058GerrardGainsLifeThenReturnsAnArtifact(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	rock := effectstest.PushCatalogGraveyardCard(me, "My Rock", "Artifact", "", 0, 0)
	for i := 0; i < 3; i++ {
		effectstest.PushLibraryCardForTest(opp, game.Card{Name: "Spare", TypeLine: "Sorcery", Owner: opp.ID, Controller: opp.ID})
	}
	handSize := opp.Hand.Size()
	life := effectstest.LifeOf(g, me.ID)
	f058GerrardAttack(t, g, me, opp, 0)
	effectstest.PickTriggerTargetPlayer(t, g, me.ID, opp.ID)
	effectstest.PickTriggerTarget(t, g, me.ID, rock)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LifeOf(g, me.ID); got != life+handSize {
		t.Errorf("life = %d, want %d (1 per card in the opponent's hand of %d)", got, life+handSize, handSize)
	}
	if !me.Hand.Contains(rock) {
		t.Error("the artifact card did not return to hand")
	}
}

func TestF058GerrardTapsAnotherCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	victim := effectstest.B12Creature(g, opp.ID, "Their Ogre", "Creature — Ogre", 3, 3)
	f058GerrardAttack(t, g, me, opp, 1)
	effectstest.PickTriggerTargetPlayer(t, g, me.ID, opp.ID)
	effectstest.PickTriggerTarget(t, g, me.ID, victim)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.AlliTapped(t, g, victim) {
		t.Error("the target creature is untapped")
	}
}

func TestF058GingerbehemothCostsLessPerSacrificedFood(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	for i := 0; i < 2; i++ {
		g.WithWriteLock(func() { _ = g.CreateTokenForEffect(me.ID, effects.FoodToken(), 1) })
		var food uuid.UUID
		for _, c := range g.Battlefield.Cards {
			if c.Controller == me.ID && c.HasSubtype("Food") {
				food = c.InstanceID
			}
		}
		g.WithWriteLock(func() { _ = g.SacrificePermanentForEffect(food) })
		effectstest.PassPriorityAroundTable(t, g)
	}
	if got := g.SacrificedWithSubtypeThisTurn(me.ID, "Food"); got != 2 {
		t.Fatalf("Foods sacrificed this turn = %d, want 2", got)
	}
	// {6} less {4} is {2}.
	effectstest.B10AddMana(me, "C", "C")
	f058Cast(t, g, me, game.Card{Name: "Gingerbehemoth", TypeLine: "Artifact Creature — Food Golem", ManaCost: "{6}", OracleID: f058Gingerbeh, Power: 6, Toughness: 6}, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	var id uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Gingerbehemoth" {
			id = c.InstanceID
		}
	}
	if id == uuid.Nil {
		t.Fatal("Gingerbehemoth did not resolve for {2}")
	}
}

func TestF058GingerbehemothFullPriceWithoutFoodsAndGainsLife(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.B10AddMana(me, "C", "C")
	card := game.Card{Name: "Gingerbehemoth", TypeLine: "Artifact Creature — Food Golem", ManaCost: "{6}", OracleID: f058Gingerbeh, Power: 6, Toughness: 6, InstanceID: uuid.New(), Owner: me.ID, Controller: me.ID}
	me.Hand.PushTop(card)
	if err := g.CastSpell(me.ID, card.InstanceID, game.CastSpellParams{Strict: true}); err == nil {
		t.Error("cast for {2} with no Food sacrificed")
	}
	id := effectstest.B12Push(g, me.ID, "Gingerbehemoth", "Artifact Creature — Food Golem", f058Gingerbeh, 6, 6)
	effectstest.B10AddMana(me, "C", "C", "C", "C")
	life := effectstest.LifeOf(g, me.ID)
	if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LifeOf(g, me.ID); got != life+6 {
		t.Errorf("life = %d, want %d", got, life+6)
	}
	if g.Battlefield.Contains(id) {
		t.Error("Gingerbehemoth was not sacrificed")
	}
}

func TestF058DragonKinGivesTheChosenProtectionToArtifactCreaturesAndDragons(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	golem := effectstest.B12Push(g, me.ID, "Golem", "Artifact Creature — Golem", "", 3, 3)
	drake := effectstest.B12Push(g, me.ID, "Drake", "Creature — Dragon", "", 3, 3)
	bear := effectstest.B12Push(g, me.ID, "Bear", "Creature — Bear", "", 2, 2)
	effectstest.B10AddMana(me, "C", "C", "C", "C", "C", "C", "C")
	dk := f058Cast(t, g, me, game.Card{Name: "Glorious Dragon-Kin", TypeLine: "Artifact Creature — Dragon", ManaCost: "{7}", OracleID: f058DragonKin, Power: 6, Toughness: 6}, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerColor(t, g, me.ID, "R")
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{golem, drake, dk} {
		if !effectstest.HasEffectiveKeyword(t, g, id, game.ProtectionFromColor("R")) {
			t.Errorf("%v lacks protection from red", id)
		}
	}
	if effectstest.HasEffectiveKeyword(t, g, bear, game.ProtectionFromColor("R")) {
		t.Error("a Bear has protection from red")
	}
}

func TestF058GoblinSavantPlaysAGoblinButNotABear(t *testing.T) {
	for _, tc := range []struct {
		name, typeLine string
		want           bool
	}{{"Goblin Guide", "Creature — Goblin Scout", true}, {"Wooden Thing", "Artifact", true}, {"Grizzly Bears", "Creature — Bear", false}} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.AdvanceToMain(t, g)
		sav := effectstest.PushCatalogPermanent(g, me.ID, "Goblin Savant", "Artifact Creature — Goblin Wizard", f058Savant, false)
		top := effectstest.P8LibraryTop(g, me, game.Card{Name: tc.name, TypeLine: tc.typeLine, Owner: me.ID, Controller: me.ID})
		if err := g.ActivateCatalogAbility(me.ID, sav, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
			t.Fatalf("%s: activate: %v", tc.name, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if !g.Exile.Contains(top) {
			t.Fatalf("%s: the top card was not exiled", tc.name)
		}
		if got := effectstest.GrantedPermissionOn(g, me.ID, top, game.ZoneExile) != nil; got != tc.want {
			t.Errorf("%s: may play = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestF058HonkBothModes(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	rock := effectstest.B12Push(g, opp.ID, "Their Rock", "Artifact", "", 0, 0)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	foods := func(p uuid.UUID) int {
		n := 0
		for _, c := range g.Battlefield.Cards {
			if c.Controller == p && c.HasSubtype("Food") {
				n++
			}
		}
		return n
	}
	effectstest.B10AddMana(me, "G", "G")
	f058Cast(t, g, me, game.Card{Name: "HONK!", TypeLine: "Instant", ManaCost: "{G}", OracleID: f058Honk}, game.CastSpellParams{Strict: true, Modes: []int{0}, Targets: effectstest.CardTarget(rock)})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(rock) {
		t.Error("the artifact survived")
	}
	if foods(opp.ID) != 1 || foods(me.ID) != 0 {
		t.Errorf("Foods: opponent %d (want 1), me %d (want 0)", foods(opp.ID), foods(me.ID))
	}
	f058Cast(t, g, me, game.Card{Name: "HONK!", TypeLine: "Instant", ManaCost: "{G}", OracleID: f058Honk}, game.CastSpellParams{Strict: true, Modes: []int{1}, Targets: effectstest.CardTarget(bear)})
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterCount(g, bear, game.CounterPlusOne); got != 1 {
		t.Errorf("+1/+1 counters = %d, want 1", got)
	}
	if foods(me.ID) != 1 {
		t.Errorf("my Foods = %d, want 1", foods(me.ID))
	}
}
