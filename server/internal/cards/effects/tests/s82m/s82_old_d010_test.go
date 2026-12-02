package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d010_test.go — Odyssey, gap batch d010 (#5613, S82).

const (
	d010AuraGraft      = "00317e4f-0228-469a-9789-fb6c39976860"
	d010AvenShrine     = "09c450cf-5f22-45c2-86ed-21b85552a96f"
	d010AvenWindreader = "8406b724-a824-4905-83e0-a6c02d7f72e3"
	d010BalancingAct   = "4c68282b-776f-463a-9652-f611538c53ee"
	d010Beguiler       = "928a7fbc-ba34-42a9-947e-0f3bf1cba152"
	d010Griffin        = "0ef74c49-0825-4201-b23b-dc6c6bbadacb"
	d010Bamboozle      = "a1eccd85-d243-4d27-bf49-d3ac816159e4"
	d010BattleStrain   = "c4d49ecc-8650-4e91-9a39-a4a25213a5f7"
	d010BlazingSalvo   = "e6681d22-821a-47c8-9c0d-042a7d44f843"
	d010BlessedOrator  = "c0856fea-cbdc-427b-ae00-bfd9311f284f"
	// Other batches' cards, used as fixtures.
	d010Desire  = "95db05eb-2c25-43f2-8e18-dfc64f490634"
	d010Afflict = "471f6ad3-cf01-42dd-a519-ea8e13039fea"
)

func TestOldD010CardsAreRegisteredFull(t *testing.T) {
	for name, oracle := range map[string]string{
		"Aura Graft": d010AuraGraft, "Aven Shrine": d010AvenShrine, "Aven Windreader": d010AvenWindreader,
		"Balancing Act": d010BalancingAct, "Balshan Beguiler": d010Beguiler, "Balshan Griffin": d010Griffin,
		"Bamboozle": d010Bamboozle, "Battle Strain": d010BattleStrain, "Blazing Salvo": d010BlazingSalvo,
		"Blessed Orator": d010BlessedOrator,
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

func TestOldD010AuraGraftTakesTheAuraAndMovesIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	aura := effectstest.PushCatalogPermanent(g, opp.ID, "Aboshan's Desire", "Enchantment — Aura", d010Desire, false)
	g.WithWriteLock(func() {
		if err := g.AttachForEffect(aura, game.TargetRef{Kind: game.TargetCard, ID: theirs}); err != nil {
			t.Fatalf("attach: %v", err)
		}
	})
	effectstest.CastCatalogSpell(t, g, "Aura Graft", "Instant", d010AuraGraft, effectstest.CardTarget(aura))
	effectstest.PassPriorityAroundTable(t, g)
	p := effectstest.PendingChooseCards(t, g, me.ID)
	if effectstest.HasID(p.ChooseCards, theirs) {
		t.Error("its current host is not offered")
	}
	if !effectstest.HasID(p.ChooseCards, mine) {
		t.Fatalf("my creature should be offered; got %v", p.ChooseCards)
	}
	effectstest.AnswerChooseCards(t, g, me.ID, mine)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.AttachedTo(t, g, aura, mine) {
		t.Error("the Aura should be attached to my creature")
	}
	if c := effectstest.LayeredCard(t, g, aura); c.Controller != me.ID {
		t.Errorf("Aura controller = %v, want me", c.Controller)
	}
}

func TestOldD010AuraGraftNeedsAnAttachedAura(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	if err := effectstest.CastCatalogSpellErrStrict(t, g, "Aura Graft", "Instant", d010AuraGraft, effectstest.CardTarget(bear)); err == nil {
		t.Fatal("a creature is not an Aura")
	}
}

func TestOldD010AvenShrineGainsLifePerSameNamedGraveyardCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, opp.ID, "Aven Shrine", "Enchantment", d010AvenShrine, false)
	effectstest.PushGraveyardCardForTest(me, "Afflict")
	effectstest.PushGraveyardCardForTest(opp, "Afflict")
	effectstest.PushGraveyardCardForTest(opp, "Something Else")
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 3, 3)
	effectstest.Mm2Library(me, effectstest.Mm2Spell("Top"))
	life, oppLife := me.Life, opp.Life
	effectstest.CastCatalogSpell(t, g, "Afflict", "Instant", d010Afflict, effectstest.CardTarget(bear))
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+2 {
		t.Errorf("the caster gains 2 (two Afflicts in graveyards): life %d, want %d", me.Life, life+2)
	}
	if opp.Life != oppLife {
		t.Errorf("the Shrine's controller gains nothing for another player's spell: %d vs %d", opp.Life, oppLife)
	}
}

func TestOldD010AvenWindreaderRevealsTheTopCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	reader := effectstest.B12Push(g, me.ID, "Aven Windreader", "Creature — Bird Soldier Wizard", d010AvenWindreader, 3, 3)
	top := effectstest.Mm2Library(opp, effectstest.Mm2Spell("Revealed One"), effectstest.Mm2Spell("Second"))
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatMana(t, g, me, "{U}{C}")
	before := effectstest.CountEvents(g, game.EventRevealCards)
	if err := g.ActivateCatalogAbility(me.ID, reader, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountEvents(g, game.EventRevealCards) - before; got != 1 {
		t.Errorf("%d reveal events, want 1", got)
	}
	if c, _ := opp.Library.Top(); c.InstanceID != top[0] {
		t.Error("the revealed card stays on top")
	}
}

func TestOldD010BalancingActBalancesPermanentsAndCards(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	// The opponent has the fewest permanents (two) and cards (one).
	for i := 0; i < 4; i++ {
		effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	}
	effectstest.B12Permanent(g, opp.ID, "Island", "Basic Land — Island")
	effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	for _, p := range g.Seats[2:] {
		effectstest.B12Permanent(g, p.ID, "Forest", "Basic Land — Forest")
		effectstest.B12Creature(g, p.ID, "Bear", "Creature — Bear", 2, 2)
		effectstest.B12Creature(g, p.ID, "Bear", "Creature — Bear", 2, 2)
	}
	for len(me.Hand.Cards) < 5 {
		me.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Filler", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
	}
	for len(opp.Hand.Cards) > 1 {
		opp.Hand.Cards = opp.Hand.Cards[:len(opp.Hand.Cards)-1]
	}
	for _, p := range g.Seats[2:] {
		for len(p.Hand.Cards) > 3 {
			p.Hand.Cards = p.Hand.Cards[:len(p.Hand.Cards)-1]
		}
		for len(p.Hand.Cards) < 3 {
			p.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Filler", TypeLine: "Sorcery", Owner: p.ID, Controller: p.ID})
		}
	}
	effectstest.CastCatalogSpell(t, g, "Balancing Act", "Sorcery", d010BalancingAct, nil)
	effectstest.PassPriorityAroundTable(t, g)
	for i := 0; i < 60; i++ {
		answered := false
		for _, seat := range g.Seats {
			c := effectstest.LatestChooseCards(g, seat.ID)
			if c == nil || len(c.ChooseCards) == 0 {
				continue
			}
			n := c.ChooseMin
			if n == 0 {
				n = 1
			}
			if n > len(c.ChooseCards) {
				n = len(c.ChooseCards)
			}
			if err := g.ResolveChooseCards(c.ID, seat.ID, c.ChooseCards[:n]); err != nil {
				t.Fatalf("ResolveChooseCards: %v", err)
			}
			answered = true
			break
		}
		effectstest.PassPriorityAroundTable(t, g)
		if !answered && effectstest.StackFullyEmpty(g) {
			break
		}
	}
	for _, p := range g.Seats {
		perms := 0
		for _, c := range g.Battlefield.Cards {
			if c.Controller == p.ID {
				perms++
			}
		}
		if perms != 2 {
			t.Errorf("seat %v ends with %d permanents, want 2", p.ID, perms)
		}
		if p.Hand.Size() != 1 {
			t.Errorf("seat %v ends with %d cards in hand, want 1", p.ID, p.Hand.Size())
		}
	}
}

func TestOldD010BalshanBeguilerPutsOneRevealedCardInTheGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	b := effectstest.B12Push(g, me.ID, "Balshan Beguiler", "Creature — Human Wizard", d010Beguiler, 1, 1)
	ids := effectstest.Mm2Library(opp, effectstest.Mm2Spell("First"), effectstest.Mm2Spell("Second"), effectstest.Mm2Spell("Third"))
	effectstest.BrAttack(t, g, b)
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	effectstest.PassPriorityAroundTable(t, g)
	p := effectstest.PendingChooseCards(t, g, me.ID)
	if len(p.ChooseCards) != 2 || !effectstest.HasID(p.ChooseCards, ids[0]) || !effectstest.HasID(p.ChooseCards, ids[1]) {
		t.Fatalf("offered %v, want the top two", p.ChooseCards)
	}
	effectstest.AnswerChooseCards(t, g, me.ID, ids[1])
	if !opp.Graveyard.Contains(ids[1]) {
		t.Error("the chosen card goes to their graveyard")
	}
	if c, _ := opp.Library.Top(); c.InstanceID != ids[0] {
		t.Error("the other revealed card stays on top")
	}
}

func TestOldD010BalshanGriffinBouncesItselfForADiscard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	griffin := effectstest.B12Push(g, me.ID, "Balshan Griffin", "Creature — Griffin", d010Griffin, 3, 2)
	effectstest.AdvanceToMain(t, g)
	extra := effectstest.HandCardOf(g, me, "Extra", "Sorcery", "{1}", "")
	effectstest.FloatMana(t, g, me, "{U}{C}")
	if err := g.ActivateCatalogAbility(me.ID, griffin, 0, game.ActivateAbilityParams{DiscardIDs: []uuid.UUID{extra}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if _, ok := effectstest.BattlefieldCard(g, griffin); ok {
		t.Error("the Griffin should be back in hand")
	}
	if !me.Graveyard.Contains(extra) {
		t.Error("the discard is a cost")
	}
}

func TestOldD010BamboozleBuriesTwoAndOrdersTheRest(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	ids := effectstest.Mm2Library(opp, effectstest.Mm2Spell("A"), effectstest.Mm2Spell("B"), effectstest.Mm2Spell("C"), effectstest.Mm2Spell("D"), effectstest.Mm2Spell("E"))
	effectstest.CastCatalogSpell(t, g, "Bamboozle", "Sorcery", d010Bamboozle, []game.TargetRef{effectstest.PlayerTarget(opp.ID)})
	effectstest.PassPriorityAroundTable(t, g)
	p := effectstest.PendingChooseCards(t, g, me.ID)
	if len(p.ChooseCards) != 4 || effectstest.HasID(p.ChooseCards, ids[4]) {
		t.Fatalf("offered %v, want exactly the top four", p.ChooseCards)
	}
	effectstest.AnswerChooseCards(t, g, me.ID, ids[0], ids[2])
	if !opp.Graveyard.Contains(ids[0]) || !opp.Graveyard.Contains(ids[2]) {
		t.Error("the two chosen cards go to their graveyard")
	}
	choice := effectstest.PutInLibraryChoiceFor(g, me.ID)
	if choice == nil {
		t.Fatal("no ordering prompt for the rest")
	}
	if err := g.ResolvePutInLibrary(choice.ID, me.ID, nil, []uuid.UUID{ids[3], ids[1]}); err != nil {
		t.Fatalf("order: %v", err)
	}
	if c, _ := opp.Library.Top(); c.InstanceID != ids[3] {
		t.Error("the first card named is on top")
	}
	if opp.Library.Size() != 3 {
		t.Errorf("library %d, want 3 (the two ordered cards and the fifth)", opp.Library.Size())
	}
}

func TestOldD010BamboozleWithAShortLibraryBuriesWhatIsThere(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	ids := effectstest.Mm2Library(opp, effectstest.Mm2Spell("Only"))
	effectstest.CastCatalogSpell(t, g, "Bamboozle", "Sorcery", d010Bamboozle, []game.TargetRef{effectstest.PlayerTarget(opp.ID)})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, ids[0])
	if !opp.Graveyard.Contains(ids[0]) {
		t.Error("the only card goes to the graveyard")
	}
}

func TestOldD010BattleStrainHitsTheBlockersController(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Battle Strain", "Enchantment", d010BattleStrain, false)
	attacker := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Bear", 1, 9)
	blocker := effectstest.B12Creature(g, opp.ID, "Blocker", "Creature — Bear", 1, 9)
	life, myLife := opp.Life, me.Life
	effectstest.BrAttack(t, g, attacker)
	if err := g.DeclareBlocker(blocker, attacker); err != nil {
		t.Fatal(err)
	}
	effectstest.LockInBlocks(t, g)
	effectstest.InitSettle(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-1 {
		t.Errorf("blocker's controller life %d, want %d", opp.Life, life-1)
	}
	if me.Life != myLife {
		t.Errorf("the Strain's controller takes nothing: %d vs %d", me.Life, myLife)
	}
}

func TestOldD010BlazingSalvoDealsThreeUnlessTheControllerTakesFive(t *testing.T) {
	for _, take := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		opp := g.Seats[1]
		bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 4, 4)
		life := opp.Life
		effectstest.CastCatalogSpell(t, g, "Blazing Salvo", "Instant", d010BlazingSalvo, effectstest.CardTarget(bear))
		effectstest.PassPriorityAroundTable(t, g)
		if effectstest.AnswerPayUnless(t, g, opp.ID, take) == nil {
			t.Fatal("the creature's controller was not asked")
		}
		effectstest.PassPriorityAroundTable(t, g)
		dmg, lost := effectstest.DamageMarkedOn(g, bear), life-opp.Life
		if take && (dmg != 0 || lost != 5) {
			t.Errorf("took 5: creature damage %d, life lost %d; want 0 and 5", dmg, lost)
		}
		if !take && (dmg != 3 || lost != 0) {
			t.Errorf("declined: creature damage %d, life lost %d; want 3 and 0", dmg, lost)
		}
	}
}

func TestOldD010BlessedOratorGivesOthersZeroPlusOne(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	orator := effectstest.B12Push(g, me.ID, "Blessed Orator", "Creature — Human Cleric", d010BlessedOrator, 1, 4)
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Bear", 2, 2)
	if p, tough := effectstest.Mrd2Size(t, g, mine); p != 2 || tough != 3 {
		t.Errorf("my other creature is %d/%d, want 2/3", p, tough)
	}
	if p, tough := effectstest.Mrd2Size(t, g, orator); p != 1 || tough != 4 {
		t.Errorf("the Orator is %d/%d, want 1/4", p, tough)
	}
	if p, tough := effectstest.Mrd2Size(t, g, theirs); p != 2 || tough != 2 {
		t.Errorf("their creature is %d/%d, want 2/2", p, tough)
	}
}
