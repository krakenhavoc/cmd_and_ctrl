package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d046_test.go — gap batch d046 (S82 OLD, #5610). Every card is the real
// catalog entry played through the engine.

const (
	d046Dealer   = "52d10e81-c8ae-44bb-bb83-f4fe737f30d7"
	d046Inspirit = "90fd82e8-f638-4ba4-a03c-a30d46f93a39"
	d046Crusher  = "ba4c9337-4cdf-44d8-849b-ffd808e5407d"
	d046Will     = "a84c9507-d054-4770-84f3-5a4b5a01d826"
	d046Kaboom   = "c92802ff-484c-4d55-aba4-c3a000264113"
	d046Summons  = "8b6ef0a2-cd90-44c8-8f11-e1983f2b1dfd"
	d046Shaker   = "1300dc30-a089-41f5-b1a7-e4779ebb73ef"
	d046Skill    = "e7819a6d-a518-4400-8e30-2a528878fd8a"
	d046Fogbeast = "174dfb7f-fe1e-4089-80c4-1788a9307263"
	d046Guile    = "f371cdaf-7ab8-4555-8c96-61dfbf8c0179"
)

func TestS82OldD046EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d046Dealer: "Information Dealer", d046Inspirit: "Inspirit", d046Crusher: "Ironfist Crusher",
		d046Will: "Ixidor's Will", d046Kaboom: "Kaboom!", d046Summons: "Kamahl's Summons",
		d046Shaker: "Krosan Groundshaker", d046Skill: "Lavamancer's Skill", d046Fogbeast: "Leery Fogbeast",
		d046Guile: "Mage's Guile",
	} {
		effectstest.CmdrB21AssertFull(t, oracle, name)
	}
}

func TestS82OldD046MagesGuileGivesShroudAndCycles(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Mage's Guile", "Instant", d046Guile, effectstest.CardRefs(bear))
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HasEffectiveKeyword(t, g, bear, "shroud") {
		t.Error("the Bear did not gain shroud")
	}
	spec, _ := effects.Lookup(d046Guile)
	if len(spec.Activated) != 1 {
		t.Errorf("Mage's Guile has %d activated abilities, want its cycling", len(spec.Activated))
	}
}

func TestS82OldD046InspiritUntapsAndGivesPlusTwoPlusFour(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == bear {
				g.Battlefield.Cards[i].Tapped = true
			}
		}
	})
	effectstest.CastCatalogSpell(t, g, "Inspirit", "Instant", d046Inspirit, effectstest.CardRefs(bear))
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.B16Tapped(t, g, bear) {
		t.Error("the Bear is still tapped")
	}
	if p, to := effectstest.EffectivePower(t, g, bear), effectstest.EffectiveToughness(t, g, bear); p != 4 || to != 6 {
		t.Errorf("the Bear is %d/%d, want 4/6", p, to)
	}
}

func TestS82OldD046LeeryFogbeastPreventsAllCombatDamageWhenBlocked(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	beast := effectstest.B12Push(g, me.ID, "Leery Fogbeast", "Creature — Beast", d046Fogbeast, 4, 2)
	blocker := effectstest.B12Creature(g, opp.ID, "Blocker", "Creature — Bear", 3, 3)
	effectstest.DeclareAttack(t, g, opp.ID, beast)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(blocker, beast); err != nil {
		t.Fatalf("DeclareBlocker: %v", err)
	}
	effectstest.LockInBlocks(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.Pr7bDamageStep(t, g)
	if !g.Battlefield.Contains(beast) || !g.Battlefield.Contains(blocker) {
		t.Error("a creature died: combat damage was not prevented")
	}
	if effectstest.Pr6Marked(g, blocker) != 0 || effectstest.Pr6Marked(g, beast) != 0 {
		t.Error("damage was marked")
	}
}

func TestS82OldD046LeeryFogbeastUnblockedStillDealsDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	beast := effectstest.B12Push(g, me.ID, "Leery Fogbeast", "Creature — Beast", d046Fogbeast, 4, 2)
	effectstest.DeclareAttack(t, g, opp.ID, beast)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	effectstest.LockInBlocks(t, g)
	effectstest.Pr7bDamageStep(t, g)
	if got := effectstest.LifeOf(g, opp.ID); got != 36 {
		t.Errorf("life %d, want 36", got)
	}
}

func TestS82OldD046KrosanGroundshakerGrantsTrampleToABeastOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	shaker := effectstest.B12Push(g, me.ID, "Krosan Groundshaker", "Creature — Beast", d046Shaker, 6, 6)
	beast := effectstest.B12Creature(g, me.ID, "Ox", "Creature — Beast", 2, 2)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.ApaMana(me, "G", "G")
	if err := g.ActivateCatalogAbility(me.ID, shaker, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bear)}); err == nil {
		t.Fatal("a non-Beast was accepted")
	}
	effectstest.B16Activate(t, g, me.ID, shaker, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(beast)})
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HasEffectiveKeyword(t, g, beast, "trample") {
		t.Error("the Beast did not gain trample")
	}
	if effectstest.HasEffectiveKeyword(t, g, bear, "trample") {
		t.Error("the Bear gained trample")
	}
}

func TestS82OldD046IronfistCrusherBlocksTwoAttackersAndMorphs(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	a := effectstest.B12Creature(g, me.ID, "A", "Creature — Bear", 1, 1)
	b := effectstest.B12Creature(g, me.ID, "B", "Creature — Bear", 1, 1)
	crusher := effectstest.B12Push(g, opp.ID, "Ironfist Crusher", "Creature — Human Soldier", d046Crusher, 2, 4)
	effectstest.DeclareAttack(t, g, opp.ID, a, b)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(crusher, a); err != nil {
		t.Fatalf("first block: %v", err)
	}
	if err := g.DeclareBlocker(crusher, b); err != nil {
		t.Fatalf("second block: %v", err)
	}
	spec, _ := effects.Lookup(d046Crusher)
	found := false
	for _, ac := range spec.AlternativeCosts {
		if ac.Key == "morph" && ac.FaceDown != nil && ac.FaceDown.FaceUpCost == "{3}{W}" && ac.ManaCost == "{3}" {
			found = true
		}
	}
	if !found {
		t.Error("Ironfist Crusher has no Morph {3}{W}")
	}
}

func TestS82OldD046InformationDealerLooksAtAsManyAsThereAreWizards(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	dealer := effectstest.B12Push(g, me.ID, "Information Dealer", "Creature — Human Wizard", d046Dealer, 1, 1)
	effectstest.B12Creature(g, opp.ID, "Their Wizard", "Creature — Human Wizard", 1, 1)
	effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	for i := 0; i < 5; i++ {
		effectstest.B10LibraryTop(me, "Card", "Sorcery", "", 0, 0)
	}
	effectstest.B16Activate(t, g, me.ID, dealer, 0, game.ActivateAbilityParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.PendingOfKind(g, game.PendingChoiceLookAtTop)
	if c == nil {
		t.Fatal("no look-at prompt")
	}
	if len(c.ScryCards) != 2 {
		t.Errorf("looked at %d cards, want 2 (two Wizards)", len(c.ScryCards))
	}
}

func TestS82OldD046IxidorsWillTaxesTwoPerWizard(t *testing.T) {
	for wizards, want := range map[int]string{1: "{2}", 3: "{6}"} {
		g := effectstest.NewCatalogGame(t)
		caster, them := g.Seats[0], g.Seats[1]
		for i := 0; i < wizards; i++ {
			effectstest.B12Creature(g, caster.ID, "Wizard", "Creature — Human Wizard", 1, 1)
		}
		effectstest.AdvanceToMain(t, g)
		victim := effectstest.CastCatalogSpell(t, g, "Their Sorcery", "Sorcery", "", nil)
		spell := effectstest.HandCardFull(them, "Ixidor's Will", "Instant", "", d046Will, []string{"U"})
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority to the responder: %v", err)
		}
		if err := g.CastSpell(them.ID, spell, game.CastSpellParams{Targets: effectstest.CardRefs(victim)}); err != nil {
			t.Fatalf("casting Ixidor's Will: %v", err)
		}
		effectstest.PassUntilTaxed(t, g, caster.ID)
		prompt := effectstest.AnswerPayUnless(t, g, caster.ID, false)
		if prompt.PayCost != want {
			t.Errorf("%d Wizards: the tax is %q, want %s", wizards, prompt.PayCost, want)
		}
		if g.Stack.Contains(victim) {
			t.Error("a declined tax must counter the spell")
		}
	}
}

func TestS82OldD046KamahlsSummonsMakesABearPerRevealedCreatureCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() { me.Hand.Cards, opp.Hand.Cards = nil, nil })
	mine := []uuid.UUID{
		effectstest.B20HandCard(me, "Creature A", "Creature — Bear"),
		effectstest.B20HandCard(me, "Creature B", "Creature — Bear"),
		effectstest.B20HandCard(me, "Sorcery", "Sorcery"),
	}
	theirs := effectstest.B20HandCard(opp, "Creature C", "Creature — Bear")
	effectstest.CastCatalogSpell(t, g, "Kamahl's Summons", "Sorcery", d046Summons, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.SlChoose(t, g, me.ID, mine[0], mine[1])
	effectstest.SlChoose(t, g, opp.ID, theirs)
	effectstest.PassPriorityAroundTable(t, g)
	count := func(owner uuid.UUID) int {
		n := 0
		for _, c := range g.Battlefield.Cards {
			if c.Controller == owner && c.Name == "Bear" && c.IsToken() {
				n++
			}
		}
		return n
	}
	if count(me.ID) != 2 || count(opp.ID) != 1 {
		t.Errorf("Bears: %d for the caster, %d for the opponent, want 2 and 1", count(me.ID), count(opp.ID))
	}
	if len(me.Hand.Cards) != 3 {
		t.Errorf("revealed cards stay in hand: hand %d, want 3", len(me.Hand.Cards))
	}
}

func TestS82OldD046KaboomDealsTheNonlandCardsManaValueToEachTarget(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp, third := g.Seats[0], g.Seats[1], g.Seats[2]
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() { me.Library.Cards = nil })
	// Pushed bottom to top: the top card is a Forest, a land, then a 3-drop, then a 5-drop.
	five := effectstest.B10LibraryTop(me, "Five", "Creature — Bear", "{3}{G}{G}", 5, 5)
	three := effectstest.B10LibraryTop(me, "Three", "Creature — Bear", "{2}{G}", 3, 3)
	land := effectstest.B10LibraryTop(me, "Forest", "Basic Land — Forest", "", 0, 0)
	effectstest.CastCatalogSpell(t, g, "Kaboom!", "Sorcery", d046Kaboom,
		[]game.TargetRef{effectstest.PbPlayer(opp.ID), effectstest.PbPlayer(third.ID)})
	effectstest.PassPriorityAroundTable(t, g)
	// The first target revealed the Forest and the 3-drop: two cards, so an ordering
	// prompt. The second target's single 5-drop is a pile of one, with no order.
	order := effectstest.PutInLibraryChoiceFor(g, me.ID)
	if order == nil {
		t.Fatal("no ordering prompt for the first target's revealed cards")
	}
	if err := g.ResolvePutInLibrary(order.ID, me.ID, []uuid.UUID{land, three}, nil); err != nil {
		t.Fatalf("ResolvePutInLibrary: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LifeOf(g, opp.ID); got != 37 {
		t.Errorf("first target life %d, want 37 (the 3-drop)", got)
	}
	if got := effectstest.LifeOf(g, third.ID); got != 35 {
		t.Errorf("second target life %d, want 35 (the 5-drop)", got)
	}
	// Index 0 is the bottom: the second target's 5-drop went under the first pair.
	if len(me.Library.Cards) != 3 || me.Library.Cards[0].InstanceID != five {
		t.Errorf("the revealed cards are not on the bottom of the library (%d cards)", len(me.Library.Cards))
	}
}

func TestS82OldD046LavamancersSkillGrantsOneDamageAndTwoToAWizard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	wizard := effectstest.B12Creature(g, me.ID, "Wizard", "Creature — Human Wizard", 1, 1)
	foe := effectstest.B12Creature(g, opp.ID, "Foe", "Creature — Ogre", 1, 5)
	effectstest.AdvanceToMain(t, g)
	effectstest.AuraCast(t, g, "Lavamancer's Skill", d046Skill, bear)
	effectstest.AuraCast(t, g, "Lavamancer's Skill", d046Skill, wizard)
	effectstest.B16Activate(t, g, me.ID, bear, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(foe)})
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.Pr6Marked(g, foe); got != 1 {
		t.Errorf("a non-Wizard dealt %d, want 1", got)
	}
	if err := g.ActivateCatalogAbility(me.ID, bear, 1, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(foe)}); err == nil {
		t.Error("a non-Wizard has the two-damage ability")
	}
	effectstest.B16Activate(t, g, me.ID, wizard, 1, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(foe)})
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.Pr6Marked(g, foe); got != 3 {
		t.Errorf("after the Wizard's two, the Foe has %d damage, want 3", got)
	}
}
