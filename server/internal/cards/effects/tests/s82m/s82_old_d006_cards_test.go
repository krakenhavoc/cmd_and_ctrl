package testss82m

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d006_cards_test.go — Torment, gap batch d006 (#5612, S82 OLD).
// Every test plays the real catalog entry through the engine.

const (
	oldD006Aven     = "1a5f1670-3e71-4379-90ee-a883c8dc6070"
	oldD006Barb     = "ee51365b-9f36-44a7-8706-ae5b2f86bd29"
	oldD006Centaur  = "2fd1707b-917c-4842-a5c6-dfffbedcf918"
	oldD006Nomad    = "9bf9870e-32a3-494c-bd42-f9f013463619"
	oldD006Imp      = "7192ff07-9a84-49ad-a40c-ce255ce21544"
	oldD006Rancid   = "c1972a20-5308-4ee4-b234-751b805d30e4"
	oldD006Hero     = "5562b4bd-1485-47d4-a087-d93dafc37272"
	oldD006Restless = "65f1dd09-0640-47f8-8bfd-7aceaa5646a6"
	oldD006Retraced = "a97f2f2a-5a8c-4f8a-99d1-83ebc4b0bdba"
	oldD006Shade    = "682a6d77-e8cd-4bf2-b777-7793101e0fd3"
)

func TestOldD006CardsAreRegisteredAndWhole(t *testing.T) {
	for oracle, name := range map[string]string{
		oldD006Aven: "Possessed Aven", oldD006Barb: "Possessed Barbarian", oldD006Centaur: "Possessed Centaur",
		oldD006Nomad: "Possessed Nomad", oldD006Imp: "Putrid Imp", oldD006Rancid: "Rancid Earth",
		oldD006Hero: "Reborn Hero", oldD006Restless: "Restless Dreams", oldD006Retraced: "Retraced Image",
		oldD006Shade: "Shade's Form",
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

func oldD006Cast(t *testing.T, g *game.Game, me *game.Player, name, typeLine, oracle, cost string, params game.CastSpellParams) (uuid.UUID, error) {
	t.Helper()
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: cost, OracleID: oracle, Owner: me.ID, Controller: me.ID})
	})
	params.Strict = true
	return id, g.CastSpell(me.ID, id, params)
}

func TestOldD006PossessedCreaturesChangeAtThreshold(t *testing.T) {
	for _, tc := range []struct {
		name, oracle, typeLine, keyword, victimColor string
	}{
		{"Possessed Aven", oldD006Aven, "Creature — Bird Soldier Horror", "flying", "U"},
		{"Possessed Barbarian", oldD006Barb, "Creature — Human Barbarian Horror", "first strike", "R"},
		{"Possessed Centaur", oldD006Centaur, "Creature — Centaur Horror", "trample", "G"},
		{"Possessed Nomad", oldD006Nomad, "Creature — Human Nomad Horror", "vigilance", "W"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp, _ := effectstest.BlbB1Seats(g)
			id := effectstest.B21Push(g, me.ID, tc.name, tc.typeLine, tc.oracle, 3, 3, tc.victimColor)
			victim := effectstest.B21Push(g, opp.ID, "Victim", "Creature — Bear", "", 2, 2, tc.victimColor)
			other := effectstest.B21Push(g, opp.ID, "Bystander", "Creature — Bear", "", 2, 2, "B")
			effectstest.BlbMPFillGraveyard(g, me, 6)
			if p, th := effectstest.PtOf(t, g, id); p != 3 || th != 3 {
				t.Fatalf("below threshold %d/%d, want 3/3", p, th)
			}
			if got := effectstest.EffectiveColors(t, g, id); !slices.Equal(got, []string{tc.victimColor}) {
				t.Errorf("below threshold colours %v", got)
			}
			if idx, _ := effectstest.GrantedActivatedIndex(t, g, id); idx >= 0 {
				t.Error("an activated ability below threshold")
			}
			effectstest.BlbMPFillGraveyard(g, me, 1)
			if p, th := effectstest.PtOf(t, g, id); p != 4 || th != 4 {
				t.Errorf("at threshold %d/%d, want 4/4", p, th)
			}
			if got := effectstest.EffectiveColors(t, g, id); !slices.Equal(got, []string{"B"}) {
				t.Errorf("at threshold colours %v, want black only", got)
			}
			if !effectstest.HasKeywordOnBattlefield(t, g, id, tc.keyword) {
				t.Errorf("lost %s", tc.keyword)
			}
			idx, ref := effectstest.GrantedActivatedIndex(t, g, id)
			if idx < 0 {
				t.Fatal("no granted ability at threshold")
			}
			effectstest.B06AddMana(me, "B", "B", "B")
			if err := g.ActivateCatalogAbility(me.ID, id, idx, game.ActivateAbilityParams{Ref: ref, Targets: effectstest.CardTarget(other)}); err == nil {
				t.Fatal("destroyed a creature of the wrong colour")
			}
			effectstest.B16Activate(t, g, me.ID, id, idx, game.ActivateAbilityParams{Ref: ref, Targets: effectstest.CardTarget(victim)})
			if g.Battlefield.Contains(victim) {
				t.Error("the target creature survived")
			}
			if !g.Battlefield.Contains(other) {
				t.Error("another creature died")
			}
		})
	}
}

func TestOldD006PutridImpLoftsForADiscardAndShrinksAtThreshold(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, imp := effectstest.OdyB3Source(t, g, "Putrid Imp", "Creature — Zombie Imp", oldD006Imp)
	if err := g.ActivateCatalogAbility(me.ID, imp, 0, game.ActivateAbilityParams{}); err == nil {
		t.Fatal("activated with nothing to discard")
	}
	spare := effectstest.HandCard(me, "Spare", "Sorcery")
	effectstest.B16Activate(t, g, me.ID, imp, 0, game.ActivateAbilityParams{DiscardIDs: []uuid.UUID{spare}})
	if !effectstest.HasKeywordOnBattlefield(t, g, imp, "flying") {
		t.Error("no flying after the discard")
	}
	effectstest.BlbMPFillGraveyard(g, me, 5)
	if p, th := effectstest.PtOf(t, g, imp); p != 1 || th != 1 {
		t.Fatalf("below threshold %d/%d", p, th)
	}
	effectstest.BlbMPFillGraveyard(g, me, 1)
	if p, th := effectstest.PtOf(t, g, imp); p != 2 || th != 2 {
		t.Errorf("at threshold %d/%d, want 2/2", p, th)
	}
	if effectstest.RestrictionsOf(t, g, imp)&game.CantBlock == 0 {
		t.Error("can block at threshold")
	}
}

func TestOldD006RancidEarthDestroysALandAndSweepsAtThreshold(t *testing.T) {
	for _, tc := range []struct {
		cards int
		sweep bool
	}{{3, false}, {7, true}} {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
		land := effectstest.B12Creature(g, opp.ID, "Forest", "Basic Land — Forest", 0, 0)
		bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 3, 3)
		for i := 0; i < tc.cards; i++ {
			effectstest.PushGraveyardCardTyped(me, "Old Card", "Sorcery")
		}
		if _, err := oldD006Cast(t, g, me, "Rancid Earth", "Sorcery", oldD006Rancid, "{0}", game.CastSpellParams{Targets: effectstest.CardTargets(bear)}); err == nil {
			t.Fatal("targeted a creature")
		}
		myLife, theirLife := me.Life, opp.Life
		if _, err := oldD006Cast(t, g, me, "Rancid Earth", "Sorcery", oldD006Rancid, "{0}", game.CastSpellParams{Targets: effectstest.CardTargets(land)}); err != nil {
			t.Fatalf("cast: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if g.Battlefield.Contains(land) {
			t.Errorf("%d cards: the land survived", tc.cards)
		}
		if tc.sweep {
			if me.Life != myLife-1 || opp.Life != theirLife-1 {
				t.Errorf("life %d→%d and %d→%d, want 1 damage each", myLife, me.Life, theirLife, opp.Life)
			}
			if d := effectstest.DamageOn(t, g, bear); d != 1 {
				t.Errorf("the Bear has %d damage, want 1", d)
			}
		} else if me.Life != myLife || opp.Life != theirLife {
			t.Errorf("%d cards: players took damage below threshold", tc.cards)
		}
	}
}

func TestOldD006RebornHeroReturnsOnlyAtThresholdAndOnlyForWW(t *testing.T) {
	for _, tc := range []struct {
		cards    int
		pay      bool
		returned bool
	}{{5, true, false}, {7, false, false}, {7, true, true}} {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		hero := effectstest.PushCatalogPermanent(g, me.ID, "Reborn Hero", "Creature — Human Soldier", oldD006Hero, false)
		g.WithWriteLock(func() {
			c := effectstest.FindBattlefieldCardForTest(g, hero)
			c.Power, c.Toughness = 2, 2
		})
		for i := 0; i < tc.cards; i++ {
			effectstest.PushGraveyardCardTyped(me, "Old Card", "Sorcery")
		}
		effectstest.B06AddMana(me, "W", "W")
		g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(hero) })
		g.RunStateChecksForTest()
		effectstest.PassPriorityAroundTable(t, g)
		if tc.cards >= 7 {
			effectstest.AnswerPayUnless(t, g, me.ID, tc.pay)
			effectstest.PassPriorityAroundTable(t, g)
		}
		if got := g.Battlefield.Contains(hero); got != tc.returned {
			t.Errorf("%d graveyard cards, pay=%v: on battlefield = %v, want %v", tc.cards, tc.pay, got, tc.returned)
		}
	}
}

func TestOldD006RestlessDreamsDiscardsXAndReturnsXCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	a := effectstest.PushGraveyardCardTyped(me, "Bear A", "Creature — Bear")
	b := effectstest.PushGraveyardCardTyped(me, "Bear B", "Creature — Bear")
	spell := effectstest.PushGraveyardCardTyped(me, "Not A Creature", "Sorcery")
	fodder := []uuid.UUID{effectstest.HandCard(me, "Fodder", "Sorcery"), effectstest.HandCard(me, "Fodder", "Sorcery")}
	if _, err := oldD006Cast(t, g, me, "Restless Dreams", "Sorcery", oldD006Restless, "{0}",
		game.CastSpellParams{XValue: 2, DiscardIDs: fodder, Targets: effectstest.CardTargets(a, spell)}); err == nil {
		t.Fatal("targeted a noncreature card")
	}
	id, err := oldD006Cast(t, g, me, "Restless Dreams", "Sorcery", oldD006Restless, "{0}",
		game.CastSpellParams{XValue: 2, DiscardIDs: fodder, Targets: effectstest.CardTargets(a, b)})
	if err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if !me.Hand.Contains(a) || !me.Hand.Contains(b) {
		t.Error("the creature cards did not return")
	}
	if !me.Graveyard.Contains(id) {
		t.Error("the spell did not go to the graveyard")
	}
}

func TestOldD006RetracedImagePutsOnlyAMatchingNameOntoTheBattlefield(t *testing.T) {
	for _, tc := range []struct {
		inHand string
		onBF   bool
	}{{"Grizzly Bears", true}, {"Runeclaw Bear", false}} {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
		effectstest.B12Creature(g, opp.ID, "Grizzly Bears", "Creature — Bear", 2, 2)
		card := effectstest.HandCard(me, tc.inHand, "Creature — Bear")
		if _, err := oldD006Cast(t, g, me, "Retraced Image", "Sorcery", oldD006Retraced, "{0}", game.CastSpellParams{}); err != nil {
			t.Fatalf("cast: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerChooseCards(t, g, me.ID, card)
		effectstest.PassPriorityAroundTable(t, g)
		if got := g.Battlefield.Contains(card); got != tc.onBF {
			t.Errorf("%s: on the battlefield = %v, want %v", tc.inHand, got, tc.onBF)
		}
		if !tc.onBF && !me.Hand.Contains(card) {
			t.Errorf("%s left the hand without entering", tc.inHand)
		}
	}
}

func TestOldD006ShadesFormGrantsAPumpAndReturnsTheHostUnderYourControl(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp, _ := effectstest.BlbB1Seats(g)
	bear := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	aura, err := oldD006Cast(t, g, me, "Shade's Form", "Enchantment — Aura", oldD006Shade, "{0}", game.CastSpellParams{Targets: effectstest.CardTargets(bear)})
	if err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(aura) {
		t.Fatal("the Aura did not enter")
	}
	idx, ref := effectstest.GrantedActivatedIndex(t, g, bear)
	if idx < 0 {
		t.Fatal("the enchanted creature has no granted ability")
	}
	effectstest.B06AddMana(opp, "B")
	effectstest.B16Activate(t, g, opp.ID, bear, idx, game.ActivateAbilityParams{Ref: ref})
	if p := effectstest.EffectivePower(t, g, bear); p != 3 {
		t.Errorf("power %d after {B}, want 3", p)
	}
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(bear) })
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(bear) {
		t.Fatal("the creature did not return")
	}
	if c := effectstest.FindBattlefieldCardForTest(g, bear); c == nil || c.Controller != me.ID {
		t.Error("the creature did not return under the Aura controller's control")
	}
}
