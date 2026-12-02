package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d095_test.go — S82 OLD gap batch d095 (#5596, Time Spiral): each
// card played from its real catalog entry.

const (
	oldD095Tracker     = "9216c2e5-4cfe-4945-b45f-20a1e0d308a0"
	oldD095EvilEye     = "752b5a97-e2f7-43c0-b8c8-2c1efbbfbd2a"
	oldD095Devourer    = "be291913-dd50-4443-ad06-7cfd04a643eb"
	oldD095Mawcor      = "195f4bda-a5b9-4ac7-aa32-9ae5e5b0d374"
	oldD095Spirit      = "ee679e57-4f0b-4ad4-9bfd-f331f4a5fba5"
	oldD095Channeler   = "91818ad0-b22a-423c-bed6-a285f2f8c9d4"
	oldD095Interceptor = "52989a30-773d-4daf-aea3-8dbee2a947fa"
	oldD095Thief       = "860add4f-8fe4-4441-b394-f3a48d610b90"
	oldD095FungusSl    = "885c47cb-64fb-4c83-a9ca-4f2eecb7d3e5"
	oldD095Firebreath  = "893cdd4f-0b22-4ddc-98a3-5d202564ffa5"
)

func TestOldD095EveryCardIsRegisteredFull(t *testing.T) {
	for name, id := range map[string]string{
		"Durkwood Tracker": oldD095Tracker, "Evil Eye of Urborg": oldD095EvilEye,
		"Faceless Devourer": oldD095Devourer, "Fledgling Mawcor": oldD095Mawcor,
		"Flickering Spirit": oldD095Spirit, "Flowstone Channeler": oldD095Channeler,
		"Foriysian Interceptor": oldD095Interceptor, "Fortune Thief": oldD095Thief,
		"Fungus Sliver": oldD095FungusSl, "Ghitu Firebreathing": oldD095Firebreath,
	} {
		spec, ok := effects.Lookup(id)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestOldD095PrintedKeywords(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	for _, tc := range []struct {
		name, typeLine, oracle string
		keywords               []string
	}{
		{"Faceless Devourer", "Creature — Nightmare Horror", oldD095Devourer, []string{"shadow"}},
		{"Fledgling Mawcor", "Creature — Beast", oldD095Mawcor, []string{"flying"}},
		{"Flickering Spirit", "Creature — Spirit", oldD095Spirit, []string{"flying"}},
		{"Foriysian Interceptor", "Creature — Human Soldier", oldD095Interceptor, []string{"flash", "defender"}},
	} {
		id := effectstest.PushCatalogPermanent(g, me.ID, tc.name, tc.typeLine, tc.oracle, false)
		for _, kw := range tc.keywords {
			if !effectstest.HasKeywordOnBattlefield(t, g, id, kw) {
				t.Errorf("%s does not have %q", tc.name, kw)
			}
		}
	}
}

func TestOldD095DurkwoodTrackerFightsAnAttackerBothWays(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	tracker := effectstest.B12Push(g, opp.ID, "Durkwood Tracker", "Creature — Giant", oldD095Tracker, 4, 3)
	attacker := effectstest.B12Creature(g, me.ID, "My Ogre", "Creature — Ogre", 2, 4)
	idle := effectstest.B12Creature(g, me.ID, "My Idler", "Creature — Elf", 1, 1)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(attacker, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	effectstest.FloatMana(t, g, opp, "{C}{G}")
	if err := g.ActivateCatalogAbility(opp.ID, tracker, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(idle)}); err == nil {
		t.Error("a creature that is not attacking was targeted")
	}
	effectstest.B16Activate(t, g, opp.ID, tracker, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(attacker)})
	if g.Battlefield.Contains(attacker) {
		t.Error("the 2/4 attacker survived 4 damage")
	}
	if !g.Battlefield.Contains(tracker) {
		t.Fatal("the Tracker died to 2 damage")
	}
	if c, ok := effectstest.BattlefieldCard(g, tracker); !ok || c.DamageMarked != 2 {
		t.Errorf("the Tracker has damage %d, want 2", c.DamageMarked)
	}
}

func TestOldD095EvilEyeKeepsOthersHomeAndDestroysItsBlockers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	eye := effectstest.B12Push(g, me.ID, "Evil Eye of Urborg", "Creature — Eye", oldD095EvilEye, 6, 3)
	bear := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	blocker := effectstest.B12Creature(g, opp.ID, "Their Wall", "Creature — Wall", 0, 9)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(bear, opp.ID); err == nil {
		t.Error("a non-Eye creature attacked")
	}
	if err := g.DeclareAttacker(eye, opp.ID); err != nil {
		t.Fatalf("the Eye could not attack: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventBlock, Actor: opp.ID, CardID: blocker, Target: eye, Amount: 1})
	})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(blocker) {
		t.Error("the blocker survived the Eye's trigger")
	}
}

func TestOldD095FacelessDevourerExilesAShadowCreatureAndReturnsItOnLeaving(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	shade := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Their Shade", TypeLine: "Creature — Shade", Power: 2, Toughness: 2, Keywords: []string{"shadow"}})
	bear := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Their Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	devourer := effectstest.CastHoldCreature(t, g, "Faceless Devourer", "Creature — Nightmare Horror", oldD095Devourer, 2, 1)
	p := effectstest.LatestPickTarget(g, me.ID)
	if p == nil {
		t.Fatal("no pick_target prompt")
	}
	if effectstest.HasID(p.PickTargetCards, bear) || effectstest.HasID(p.PickTargetCards, devourer) {
		t.Fatal("a creature without shadow, or the Devourer itself, is a legal target")
	}
	effectstest.AssistCardSettle(t, g, me.ID, &game.TargetRef{Kind: game.TargetCard, ID: shade}, true)
	if g.Battlefield.Contains(shade) || !g.Exile.Contains(shade) {
		t.Fatal("the shadow creature was not exiled")
	}
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(devourer) })
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.NamedOnBattlefield(g, "Their Shade", opp.ID); n != 1 {
		t.Errorf("after the Devourer left, %d Shades under its owner's control, want 1", n)
	}
}

func TestOldD095FledglingMawcorPingsAnyTarget(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	mawcor := effectstest.PushCatalogPermanent(g, me.ID, "Fledgling Mawcor", "Creature — Beast", oldD095Mawcor, false)
	life := opp.Life
	effectstest.ApaActivate(t, g, me, mawcor, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)}})
	if opp.Life != life-1 {
		t.Errorf("life %d -> %d, want 1 damage", life, opp.Life)
	}
}

func TestOldD095FlickeringSpiritReturnsAsANewObject(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	spirit := effectstest.PushCatalogPermanent(g, me.ID, "Flickering Spirit", "Creature — Spirit", oldD095Spirit, false)
	effectstest.ApaMana(me, "C", "C", "C", "W")
	effectstest.ApaActivate(t, g, me, spirit, 0, game.ActivateAbilityParams{})
	if n := effectstest.NamedOnBattlefield(g, "Flickering Spirit", me.ID); n != 1 {
		t.Fatalf("%d Flickering Spirits under my control after the blink, want 1", n)
	}
	if g.Battlefield.Contains(spirit) {
		t.Error("the same object is still on the battlefield: it was not exiled and returned")
	}
}

func TestOldD095FlowstoneChannelerDiscardsForAPlusOneMinusOneHaste(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	channeler := effectstest.PushCatalogPermanent(g, me.ID, "Flowstone Channeler", "Creature — Human Spellshaper", oldD095Channeler, false)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	me.Hand.Cards = nil
	card := effectstest.PushCatalogHandCard(me, "Spare Card", "Sorcery", "")
	effectstest.ApaMana(me, "C", "R")
	effectstest.ApaActivate(t, g, me, channeler, 0, game.ActivateAbilityParams{
		Targets: effectstest.CardRefs(bear), DiscardIDs: []uuid.UUID{card},
	})
	if !me.Graveyard.Contains(card) {
		t.Error("the card was not discarded as a cost")
	}
	if p, tough := effectstest.EffectivePTOf(t, g, bear); p != 3 || tough != 1 {
		t.Errorf("the target is %d/%d, want 3/1", p, tough)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, bear, "haste") {
		t.Error("the target did not gain haste")
	}
}

func TestOldD095InterceptorBlocksTwoAttackers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	interceptor := effectstest.B12Push(g, opp.ID, "Foriysian Interceptor", "Creature — Human Soldier", oldD095Interceptor, 0, 5)
	plain := effectstest.B12Creature(g, opp.ID, "Plain Wall", "Creature — Wall", 0, 5)
	if got := effectstest.MbCapacity(t, g, interceptor); got != 2 {
		t.Fatalf("capacity = %d, want 2", got)
	}
	if got := effectstest.MbCapacity(t, g, plain); got != 1 {
		t.Fatalf("a plain creature's capacity = %d, want 1", got)
	}
	atks := effectstest.MbAttack(t, g, me, opp, 3)
	if err := effectstest.MbBlock(g, interceptor, atks...); err == nil {
		t.Fatal("the Interceptor blocked three attackers")
	}
	if err := effectstest.MbBlock(g, interceptor, atks[0], atks[1]); err != nil {
		t.Fatalf("blocking two: %v", err)
	}
	if got := effectstest.MbBlocked(t, g, interceptor); len(got) != 2 {
		t.Errorf("blocks %d attackers, want 2", len(got))
	}
}

func TestOldD095FortuneThiefFloorsLifeAtOneAgainstDamageOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Fortune Thief", "Creature — Human Rogue", oldD095Thief, false)
	me.Life = 3
	g.WithWriteLock(func() {
		if err := g.DealDamageToPlayerForEffect(opp.ID, me.ID, 5); err != nil {
			t.Fatalf("damage: %v", err)
		}
	})
	if me.Life != 1 {
		t.Errorf("life after lethal damage = %d, want 1", me.Life)
	}
	g.WithWriteLock(func() {
		if err := g.ChangePlayerLifeForEffect(opp.ID, me.ID, -5); err != nil {
			t.Fatalf("life loss: %v", err)
		}
	})
	if me.Life >= 1 {
		t.Errorf("life after losing 5 = %d, want a loss that the floor does not stop", me.Life)
	}
}

func TestOldD095FungusSliverGivesEverySliverAnEnrageCounter(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Fungus Sliver", "Creature — Fungus Sliver", oldD095FungusSl, 2, 2)
	mine := effectstest.B12Creature(g, me.ID, "My Sliver", "Creature — Sliver", 2, 5)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Sliver", "Creature — Sliver", 2, 5)
	bear := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 5)
	src := effectstest.B16Creature(g, opp.ID, "Source", "Creature — Ogre", 5, 5, "R")
	for _, id := range []uuid.UUID{mine, theirs, bear} {
		effectstest.EffectivePTOf(t, g, id) // settle the layers so the granted trigger exists
		effectstest.Cmdr2B08Damage(g, src, id, 1)
		effectstest.PassPriorityAroundTable(t, g)
	}
	for name, id := range map[string]uuid.UUID{"mine": mine, "theirs": theirs} {
		if n := effectstest.ApbCounters(g, id, game.CounterPlusOne); n != 1 {
			t.Errorf("%s Sliver has %d +1/+1 counters, want 1", name, n)
		}
	}
	if n := effectstest.ApbCounters(g, bear, game.CounterPlusOne); n != 0 {
		t.Errorf("a non-Sliver got %d counters", n)
	}
}

func TestOldD095GhituFirebreathingPumpsAndReturnsToHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	aura := effectstest.AuraCast(t, g, "Ghitu Firebreathing", oldD095Firebreath, bear)
	effectstest.AdvanceToMain(t, g)
	effectstest.ApaMana(me, "R")
	effectstest.ApaActivate(t, g, me, aura, 0, game.ActivateAbilityParams{})
	if p, _ := effectstest.EffectivePTOf(t, g, bear); p != 3 {
		t.Errorf("the enchanted creature has power %d, want 3", p)
	}
	effectstest.ApaMana(me, "R")
	effectstest.ApaActivate(t, g, me, aura, 1, game.ActivateAbilityParams{})
	if g.Battlefield.Contains(aura) || !me.Hand.Contains(aura) {
		t.Error("the Aura did not return to its owner's hand")
	}
}
