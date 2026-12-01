package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_c009_cards_test.go — S82 older-set gap batch c009 (Battlebond,
// Ixalan, Commander 2017). Every test plays the real catalog entry through
// the engine.

const (
	oldC009Fill     = "2abaab80-1d0d-4670-8e9e-f4dfc1778f98"
	oldC009Flame    = "ee17706a-edc0-4301-8330-1da539679c7a"
	oldC009Mangara  = "7a5789b3-68a2-4079-8ec5-3b5e1d2c739b"
	oldC009Buzzard  = "89acea5a-5601-4341-83a0-bde281c4bd85"
	oldC009Waker    = "ebf6ef9f-97b2-48cf-855e-d68dc7b11de4"
	oldC009Jareth   = "019aa6a6-7be8-4c3d-8f3e-4ccce2b9c3d3"
	oldC009Jedit    = "c065a7c0-272b-4b7e-a41c-7164352cd189"
	oldC009Merchant = "f6aebd42-0150-4741-84c2-4c85893640e9"
	oldC009Raksha   = "a3c672b8-9c7d-47cc-877b-580904c6d72b"
	oldC009Tiger    = "7d71a78d-fda8-424d-b343-b901a0df3acf"
)

func TestOldC009EveryCardIsRegisteredFull(t *testing.T) {
	for _, oracle := range []string{
		oldC009Fill, oldC009Flame, oldC009Mangara, oldC009Buzzard, oldC009Waker,
		oldC009Jareth, oldC009Jedit, oldC009Merchant, oldC009Raksha, oldC009Tiger,
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not in the catalog", oracle)
			continue
		}
		if spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: completeness %v with %d caveats, want Full with none", spec.Name, spec.Completeness, len(spec.Caveats))
		}
	}
}

func oldC009Activate(g *game.Game, me *game.Player, id uuid.UUID, params game.ActivateAbilityParams) error {
	params.Strict = true
	return g.ActivateCatalogAbility(me.ID, id, 0, params)
}

func TestOldC009FillWithFrightDiscardsTwoThenScries(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatForTest(g, me, "BBBB")
	effectstest.P1g2Cast(t, g, "Fill with Fright", "Sorcery", oldC009Fill, "{3}{B}", game.CastSpellParams{
		Strict:  true,
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}},
	})
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.DiscardOwed(g, opp.ID); n != 2 {
		t.Fatalf("the target owes %d discards, want 2", n)
	}
	if n := effectstest.DiscardOwed(g, me.ID); n != 0 {
		t.Errorf("the caster owes %d discards, want 0", n)
	}
	if effectstest.PendingOfKind(g, game.PendingChoiceScry) != nil {
		t.Error("the scry opened before the discard was settled")
	}
	before := opp.Hand.Size()
	effectstest.DiscardFromHand(t, g, opp.ID)
	if opp.Hand.Size() != before-2 {
		t.Errorf("hand %d → %d, want two cards discarded", before, opp.Hand.Size())
	}
	if effectstest.PendingOfKind(g, game.PendingChoiceScry) == nil {
		t.Error("the scry 2 never opened")
	}
}

func TestOldC009FillWithFrightRefusesNoTarget(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.FloatForTest(g, me, "BBBB")
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Fill with Fright", TypeLine: "Sorcery", OracleID: oldC009Fill, ManaCost: "{3}{B}", Owner: me.ID, Controller: me.ID})
	effectstest.AdvanceToMain(t, g)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err == nil {
		t.Error("cast with no target player")
	}
}

func TestOldC009FlamewaveInvokerDealsFiveToAPlayerOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SeatsForCombat(g)
	effectstest.AdvanceToMain(t, g)
	inv := effectstest.B12Push(g, me.ID, "Flamewave Invoker", "Creature — Goblin Mutant", oldC009Flame, 2, 2)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.FloatForTest(g, me, "RRRRRRRR")
	if err := oldC009Activate(g, me, inv, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bear)}); err == nil {
		t.Fatal("targeted a creature")
	}
	before := opp.Life
	if err := oldC009Activate(g, me, inv, game.ActivateAbilityParams{Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != before-5 {
		t.Errorf("life %d → %d, want 5 damage", before, opp.Life)
	}
	if err := oldC009Activate(g, me, inv, game.ActivateAbilityParams{Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}}); err == nil {
		t.Error("activated with no mana")
	}
}

func TestOldC009MangaraExilesItselfAndTheTarget(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SeatsForCombat(g)
	effectstest.AdvanceToMain(t, g)
	mangara := effectstest.B12Push(g, me.ID, "Mangara of Corondor", "Legendary Creature — Human Wizard", oldC009Mangara, 1, 1)
	foe := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	if err := oldC009Activate(g, me, mangara, game.ActivateAbilityParams{}); err == nil {
		t.Fatal("activated with no target")
	}
	if err := oldC009Activate(g, me, mangara, game.ActivateAbilityParams{Targets: effectstest.CardRefs(foe)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(mangara) || g.Battlefield.Contains(foe) {
		t.Error("Mangara and its target did not both leave the battlefield")
	}
	if effectstest.ZoneOf(g, foe) != game.ZoneExile || effectstest.ZoneOf(g, mangara) != game.ZoneExile {
		t.Errorf("zones: target %v, Mangara %v, want exile", effectstest.ZoneOf(g, foe), effectstest.ZoneOf(g, mangara))
	}
}

func TestOldC009BuzzardMakesEachOpponentDiscardWhenItDies(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	buzzard := effectstest.B12Push(g, me.ID, "Screeching Buzzard", "Creature — Bird", oldC009Buzzard, 2, 2)
	if !effectstest.HasEffectiveKeyword(t, g, buzzard, "flying") {
		t.Error("the Buzzard does not fly")
	}
	effectstest.UsgB3Destroy(t, g, buzzard)
	effectstest.PassPriorityAroundTable(t, g)
	for _, p := range g.Seats {
		want := 1
		if p.ID == me.ID {
			want = 0
		}
		if n := effectstest.DiscardOwed(g, p.ID); n != want {
			t.Errorf("%s owes %d discards, want %d", p.Name, n, want)
		}
	}
}

func TestOldC009WakerAnimatesALandWithXCounters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	waker := effectstest.B12Push(g, me.ID, "Waker of the Wilds", "Creature — Merfolk Shaman", oldC009Waker, 3, 3)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	land := effectstest.SeedLand(g, me.ID, "Forest", "Basic Land — Forest", "")
	effectstest.FloatForTest(g, me, "GGGG")
	if err := oldC009Activate(g, me, waker, game.ActivateAbilityParams{XValue: 2, Targets: effectstest.CardRefs(bear)}); err == nil {
		t.Fatal("targeted a non-land")
	}
	if err := oldC009Activate(g, me, waker, game.ActivateAbilityParams{XValue: 2, Targets: effectstest.CardRefs(land)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.IsCreatureNow(g, land) {
		t.Fatal("the land did not become a creature")
	}
	if p, tough := effectstest.PtOf(t, g, land); p != 2 || tough != 2 {
		t.Errorf("the land is %d/%d, want 2/2 from two counters", p, tough)
	}
	if !effectstest.HasEffectiveKeyword(t, g, land, "haste") {
		t.Error("the land has no haste")
	}
}

func TestOldC009JarethGetsSevenOnBlockingAndGainsProtection(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	atk := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Ogre", 0, 9)
	jareth := effectstest.B12Push(g, opp.ID, "Jareth, Leonine Titan", "Legendary Creature — Cat Giant", oldC009Jareth, 4, 7)
	effectstest.DeclareAttack(t, g, opp.ID, atk)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(jareth, atk); err != nil {
		t.Fatalf("block: %v", err)
	}
	effectstest.LockInBlocks(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.PtOf(t, g, jareth); p != 11 || tough != 14 {
		t.Errorf("Jareth is %d/%d after blocking, want 11/14", p, tough)
	}
	effectstest.FloatForTest(g, opp, "W")
	if err := oldC009Activate(g, opp, jareth, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerColor(t, g, opp.ID, "R")
	if !effectstest.EffectiveAbilitiesContain(t, g, jareth, "protection from red") {
		t.Errorf("Jareth lacks protection from red: %v", effectstest.EffectiveAbilities(t, g, jareth))
	}
}

func TestOldC009JeditMakesACatWarriorWhenItAttacks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	jedit := effectstest.B12Push(g, me.ID, "Jedit Ojanen of Efrava", "Legendary Creature — Cat Warrior", oldC009Jedit, 5, 5)
	if !effectstest.HasEffectiveKeyword(t, g, jedit, "forestwalk") {
		t.Error("Jedit has no forestwalk")
	}
	effectstest.DeclareAttack(t, g, opp.ID, jedit)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountOnBattlefieldByName(g, "Cat Warrior", me.ID); n != 1 {
		t.Fatalf("%d Cat Warrior tokens after attacking, want 1", n)
	}
}

func TestOldC009JeditMakesACatWarriorWhenItBlocks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	atk := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Ogre", 0, 9)
	jedit := effectstest.B12Push(g, opp.ID, "Jedit Ojanen of Efrava", "Legendary Creature — Cat Warrior", oldC009Jedit, 5, 5)
	effectstest.DeclareAttack(t, g, opp.ID, atk)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(jedit, atk); err != nil {
		t.Fatalf("block: %v", err)
	}
	effectstest.LockInBlocks(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountOnBattlefieldByName(g, "Cat Warrior", opp.ID); n != 1 {
		t.Fatalf("%d Cat Warrior tokens after blocking, want 1", n)
	}
}

func TestOldC009MerchantOfSecretsDrawsOnEntering(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	before := me.Hand.Size()
	effectstest.DftABCast(t, g, me, game.Card{Name: "Merchant of Secrets", TypeLine: "Creature — Human Wizard", OracleID: oldC009Merchant, Power: 1, Toughness: 1})
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != before+1 {
		t.Errorf("hand %d → %d, want one card drawn; battlefield has it: %d, stack %d", before, me.Hand.Size(), effectstest.CountOnBattlefieldByName(g, "Merchant of Secrets", me.ID), g.Stack.Size())
	}
}

func TestOldC009RakshaBuffsCatsOnlyWhileEquipped(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	raksha := effectstest.B12Push(g, me.ID, "Raksha Golden Cub", "Legendary Creature — Cat Soldier", oldC009Raksha, 3, 4)
	cat := effectstest.B12Creature(g, me.ID, "Housecat", "Creature — Cat", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Cat", "Creature — Cat", 1, 1)
	sword := effectstest.FinABEquipment(g, me.ID, "Sword")
	if p, _ := effectstest.PtOf(t, g, cat); p != 1 {
		t.Fatalf("an unequipped Raksha buffs a Cat: power %d", p)
	}
	g.WithWriteLock(func() {
		if err := g.AttachForEffect(sword, game.TargetRef{Kind: game.TargetCard, ID: raksha}); err != nil {
			t.Fatalf("attach: %v", err)
		}
	})
	if p, tough := effectstest.PtOf(t, g, cat); p != 3 || tough != 3 {
		t.Errorf("your Cat is %d/%d, want 3/3", p, tough)
	}
	if p, tough := effectstest.PtOf(t, g, raksha); p != 5 || tough != 6 {
		t.Errorf("Raksha is %d/%d, want 5/6", p, tough)
	}
	if !effectstest.HasEffectiveKeyword(t, g, cat, "double strike") {
		t.Error("your Cat has no double strike")
	}
	if p, _ := effectstest.PtOf(t, g, bear); p != 2 || effectstest.HasEffectiveKeyword(t, g, bear, "double strike") {
		t.Error("a non-Cat was buffed")
	}
	if p, _ := effectstest.PtOf(t, g, theirs); p != 1 || effectstest.HasEffectiveKeyword(t, g, theirs, "double strike") {
		t.Error("an opponent's Cat was buffed")
	}
}

func TestOldC009SehtsTigerGivesYouProtectionFromAChosenColor(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.DftABCast(t, g, me, game.Card{Name: "Seht's Tiger", TypeLine: "Creature — Cat", OracleID: oldC009Tiger, Power: 3, Toughness: 3, Keywords: []string{"flash"}})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerColor(t, g, me.ID, "B")
	var has, hasOther bool
	g.WithWriteLock(func() {
		has = g.PlayerHasKeywordLocked(me, "protection from black")
		hasOther = g.PlayerHasKeywordLocked(me, "protection from red")
	})
	if !has {
		t.Error("you did not gain protection from black")
	}
	if hasOther {
		t.Error("you gained protection from a colour that was not chosen")
	}
}
