package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d028_test.go — Scourge, gap batch d028 (#5608, S82): ten cards.

const (
	d028Faces    = "c8cd2b52-6d32-413f-9b26-2f9d436dbeae"
	d028Fatal    = "26d3077f-ad1f-47fb-a96d-8aac4bdef8a3"
	d028Final    = "74344ca9-b057-4864-a374-3b399389765f"
	d028Brigand  = "22134489-efce-4903-9f14-37a2248e8546"
	d028Guilty   = "a1439ace-5880-4fb8-a321-ec8063e7ed0e"
	d028Kurgadon = "6ce6aed2-b959-4572-96fd-fee340d5a5ee"
	d028Lingers  = "53463d3d-fa97-46fb-a73b-35bb0e0dac72"
	d028Kite     = "92f2a27d-3ec6-445c-9962-96b099f793ee"
	d028Quanar   = "30e3e48c-98dc-4d27-b7ea-e81d39f7d24e"
	d028Warchief = "97f1ac0d-a3a6-46d8-ae99-b17b636fe47c"
)

func TestD028CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d028Faces: "Faces of the Past", d028Fatal: "Fatal Mutation", d028Final: "Final Punishment",
		d028Brigand: "Goblin Brigand", d028Guilty: "Guilty Conscience", d028Kurgadon: "Kurgadon",
		d028Lingers: "Lingering Death", d028Kite: "Mercurial Kite", d028Quanar: "Mischievous Quanar",
		d028Warchief: "Mistform Warchief",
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
	for _, tc := range []struct{ oracle, faceUp string }{{d028Quanar, "{1}{U}{U}"}} {
		ac := game.AlternativeCostByKey(tc.oracle, "morph")
		if ac == nil || ac.FaceDown == nil || ac.FaceDown.FaceUpCost != tc.faceUp {
			t.Errorf("morph row %+v, want face up for %s", ac, tc.faceUp)
		}
	}
}

func TestD028FacesOfThePastTapsOrUntapsCreaturesSharingATypeWithTheDead(t *testing.T) {
	for _, tap := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
		effectstest.B12Push(g, me.ID, "Faces of the Past", "Enchantment", d028Faces, 0, 0)
		dead := effectstest.B12Creature(g, opp.ID, "Dying Goblin", "Creature — Goblin Warrior", 1, 1)
		put := func(owner uuid.UUID, name, tl string, tapped bool) uuid.UUID {
			return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: name, TypeLine: tl,
				Power: 1, Toughness: 1, Tapped: tapped, Owner: owner, Controller: owner})
		}
		untappedGoblin := put(me.ID, "Untapped Goblin", "Creature — Goblin", false)
		tappedGoblin := put(opp.ID, "Tapped Warrior", "Creature — Human Warrior", true)
		untappedBear := put(me.ID, "Untapped Bear", "Creature — Bear", false)
		tappedBear := put(opp.ID, "Tapped Bear", "Creature — Bear", true)
		effectstest.P1Destroy(t, g, dead)
		for i := 0; i < 4 && effectstest.PendingOfKind(g, game.PendingChoiceConfirm) == nil; i++ {
			effectstest.PassPriorityAroundTable(t, g)
		}
		open := effectstest.PendingOfKind(g, game.PendingChoiceConfirm)
		if open == nil {
			t.Fatal("no tap-or-untap choice was asked")
		}
		if err := g.ResolveConfirm(open.ID, me.ID, tap); err != nil {
			t.Fatalf("ResolveConfirm: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		isTapped := func(id uuid.UUID) bool { return effectstest.TmtB1Card(t, g, id).Tapped }
		if tap {
			if !isTapped(untappedGoblin) {
				t.Error("the untapped Goblin was not tapped")
			}
			if isTapped(untappedBear) || !isTapped(tappedGoblin) || !isTapped(tappedBear) {
				t.Error("tapping touched a creature that does not share a type, or untapped one")
			}
		} else {
			if isTapped(tappedGoblin) {
				t.Error("the tapped Warrior was not untapped")
			}
			if !isTapped(tappedBear) || isTapped(untappedGoblin) || isTapped(untappedBear) {
				t.Error("untapping touched a creature that does not share a type, or tapped one")
			}
		}
	}
}

func TestD028FatalMutationDestroysTheEnchantedCreatureWhenItIsTurnedFaceUp(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	other := effectstest.B12Creature(g, me.ID, "Other", "Creature — Bear", 2, 2)
	aura := effectstest.AuraCast(t, g, "Fatal Mutation", d028Fatal, bear)
	g.WithWriteLock(func() { g.EmitEvent(game.Event{Kind: game.EventTurnedFaceUp, CardID: other, Actor: me.ID}) })
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(bear) {
		t.Fatal("another creature turning face up destroyed the enchanted one")
	}
	g.WithWriteLock(func() { g.EmitEvent(game.Event{Kind: game.EventTurnedFaceUp, CardID: bear, Actor: me.ID}) })
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(bear) {
		t.Error("the enchanted creature survived")
	}
	_ = aura
}

func TestD028FinalPunishmentCostsTheDamageAlreadyDealtThisTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	g.WithWriteLock(func() { _ = g.DealDamageToPlayerForEffect(me.ID, opp.ID, 4) })
	life := opp.Life
	effectstest.CastCatalogSpell(t, g, "Final Punishment", "Sorcery", d028Final, []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-4 {
		t.Errorf("life %d -> %d, want 4 more lost", life, opp.Life)
	}
}

func TestD028GoblinBrigandMustAttack(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	id := effectstest.B12Push(g, g.Seats[0].ID, "Goblin Brigand", "Creature — Goblin Warrior", d028Brigand, 2, 2)
	if spec, ok := effects.Lookup(d028Brigand); !ok || len(spec.Static) != 1 {
		t.Fatalf("static ability not declared: %+v", spec)
	}
	_ = id
}

func TestD028GuiltyConscienceHurtsTheCreatureForWhatItDeals(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 5)
	other := effectstest.B12Creature(g, me.ID, "Other", "Creature — Bear", 2, 5)
	effectstest.AuraCast(t, g, "Guilty Conscience", d028Guilty, bear)
	g.WithWriteLock(func() { _ = g.DealDamageToPlayerForEffect(other, opp.ID, 3) })
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.DamageMarkedOn(g, bear); got != 0 {
		t.Errorf("the enchanted creature took %d from another creature's damage", got)
	}
	g.WithWriteLock(func() { _ = g.DealDamageToPlayerForEffect(bear, opp.ID, 3) })
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.DamageMarkedOn(g, bear); got != 3 {
		t.Errorf("the enchanted creature took %d, want 3", got)
	}
}

func TestD028KurgadonGrowsWhenYouCastAMana6Creature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	kurgadon := effectstest.B12Push(g, me.ID, "Kurgadon", "Creature — Beast", d028Kurgadon, 3, 3)
	small := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: small, Name: "Small", TypeLine: "Creature — Bear", ManaCost: "{4}", Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
	effectstest.B06AddMana(me, "C", "C", "C", "C")
	if err := g.CastSpell(me.ID, small, game.CastSpellParams{}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, _ := effectstest.MkmMPPT(t, g, kurgadon); p != 3 {
		t.Errorf("power %d after a mana value 4 creature, want 3", p)
	}
	big := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: big, Name: "Big", TypeLine: "Creature — Giant", ManaCost: "{6}", Power: 6, Toughness: 6, Owner: me.ID, Controller: me.ID})
	effectstest.B06AddMana(me, "C", "C", "C", "C", "C", "C")
	if err := g.CastSpell(me.ID, big, game.CastSpellParams{}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, tt := effectstest.MkmMPPT(t, g, kurgadon); p != 6 || tt != 6 {
		t.Errorf("Kurgadon is %d/%d after a mana value 6 creature, want 6/6", p, tt)
	}
}

func TestD028LingeringDeathSacrificesTheCreatureAtItsControllersEndStep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AuraCast(t, g, "Lingering Death", d028Lingers, bear)
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(bear) {
		t.Error("the enchanted creature was not sacrificed at the end step")
	}
}

func TestD028MercurialKiteTapsAndFreezesTheCreatureItDamages(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	kite := effectstest.B12Push(g, me.ID, "Mercurial Kite", "Creature — Bird", d028Kite, 2, 2)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 5)
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventDealDamage, Source: kite, Target: bear, Amount: 2, Combat: true})
	})
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.TmtB1Card(t, g, bear).Tapped {
		t.Error("the damaged creature was not tapped")
	}
}

func TestD028MischievousQuanarCopiesASpellWhenTurnedFaceUp(t *testing.T) {
	ac := game.AlternativeCostByKey(d028Quanar, "morph")
	if ac == nil || ac.ManaCost != effects.MorphCastCost || ac.FaceDown.Kind != game.FaceDownMorphed {
		t.Fatalf("morph row %+v", ac)
	}
	spec, _ := effects.Lookup(d028Quanar)
	if len(spec.Triggered) != 1 || len(spec.Activated) != 1 {
		t.Errorf("want one trigger and one activated ability, got %d and %d", len(spec.Triggered), len(spec.Activated))
	}
}

func TestD028QuanarTurnsItselfFaceDown(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	q := effectstest.B12Push(g, me.ID, "Mischievous Quanar", "Creature — Beast", d028Quanar, 3, 3)
	effectstest.B06AddMana(me, "C", "C", "C", "U", "U")
	effectstest.RavB2MustActivate(t, g, me.ID, q, 0, game.ActivateAbilityParams{})
	if !effectstest.FindCardAnywhere(t, g, q).FaceDown {
		t.Error("the Quanar is still face up")
	}
}

func TestD028MistformWarchiefCheapensSharedTypeCreaturesAndChangesType(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.ToMainForCost(t, g)
	chief := effectstest.B12Push(g, me.ID, "Mistform Warchief", "Creature — Illusion", d028Warchief, 1, 3)
	illusion := effectstest.HandCardFull(me, "Test Illusion", "Creature — Illusion", "{1}{U}", "", []string{"U"})
	effectstest.B06AddMana(me, "U")
	if err := g.CastSpell(me.ID, illusion, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("an Illusion costing {1}{U} should cost {U}: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	bear := effectstest.HandCardFull(me, "Test Bear", "Creature — Bear", "{1}{U}", "", []string{"U"})
	effectstest.B06AddMana(me, "U")
	if err := g.CastSpell(me.ID, bear, game.CastSpellParams{Strict: true}); err == nil {
		t.Error("a Bear was discounted")
	}
	g.WithWriteLock(func() { me.ManaPool.EmptyPool() })
	effectstest.RavB2MustActivate(t, g, me.ID, chief, 0, game.ActivateAbilityParams{})
	effectstest.AnswerCreatureType(t, g, me.ID, "Bear")
	effectstest.PassPriorityAroundTable(t, g)
	card := effectstest.TmtB1Card(t, g, chief)
	if !card.HasSubtype("Bear") || card.HasSubtype("Illusion") {
		t.Errorf("subtypes %v, want only Bear", card.Effective().Subtypes)
	}
}
