package testsp

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	pcRelentlessAssault = "dc1c0e8c-d0c1-445c-968f-7dec91e5d5fc"
	pcChampions         = "57e4a1c0-4218-4a07-88e7-d6083884c2b6"
	pcPathOfMettle      = "db9ea3f9-c723-422f-98cc-a3ef7ca2c290"
	pcAdeline           = "38515f89-348b-4cf3-b7bd-1f6fe4ce2fba"
	pcHelm              = "83b43aba-bf9c-4da2-967d-9daa632e97d2"
	pcMechanized        = "39d8406a-90c3-460c-b4e8-0f590573db51"
	pcVat               = "6ebdc9f3-6b23-4716-8011-48f00d7e30c8"
	pcRionya            = "be4f47e9-1bd2-4aa9-bc85-3f203ad21639"
	pcIteration         = "e4ed7935-0263-4cde-8118-ac18fffce3ef"
)

// pcLeave returns a permanent to its owner's hand.
func pcLeave(t *testing.T, g *game.Game, id uuid.UUID) {
	t.Helper()
	g.WithWriteLock(func() {
		if err := g.BounceToHandForEffect(id); err != nil {
			t.Fatalf("bounce: %v", err)
		}
	})
}

// --- #8879: once per attack declaration, in every combat -------------------

// pcSecondCombat goes from the first combat to a Relentless Assault's second
// declare attackers step.
func pcSecondCombat(t *testing.T, g *game.Game) {
	t.Helper()
	effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
	effectstest.CastCatalogSpell(t, g, "Relentless Assault", "Sorcery", pcRelentlessAssault, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.StepOnce(t, g)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
}

func TestAttackWithNOrMoreTriggersInEveryCombat(t *testing.T) {
	for _, c := range []struct {
		name, oracle, typeLine string
		attackers, owner       int
	}{
		{"Aurelia, the Law Above", effectstest.B16AureliaTheLawAboveOracle, "Legendary Creature — Angel", 3, 0},
		{"Firemane Commando", "ac675899-25bb-4f06-9c8c-bf188024495f", "Creature — Angel Soldier", 2, 0},
		{"Firemane Commando", "ac675899-25bb-4f06-9c8c-bf188024495f", "Creature — Angel Soldier", 2, 1},
		{"Chivalric Alliance", "9b8d9236-0452-4509-aca4-a53a399fff85", "Enchantment", 2, 0},
		{"Military Intelligence", "464bfcdb-a82b-4573-92a4-c5e463724fbe", "Enchantment", 2, 0},
		{"Twenty-Toed Toad", "cce643fb-cd88-457c-8f13-c203554df675", "Creature — Frog Wizard", 2, 0},
	} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.PushDiesCreatureForTest(g, g.Seats[c.owner].ID, c.name, c.oracle, c.typeLine, 4, 4)
		var team []uuid.UUID
		for range c.attackers + 1 {
			team = append(team, effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2))
		}
		draw := func(which string, want int, ids ...uuid.UUID) {
			hand := me.Hand.Size()
			effectstest.DeclareAttack(t, g, g.Seats[2].ID, ids...)
			effectstest.PassPriorityAroundTable(t, g)
			if got := me.Hand.Size() - hand; got != want {
				t.Errorf("%s (seat %d), %s: drew %d, want %d", c.name, c.owner, which, got, want)
			}
		}
		draw("first combat", 1, team...)
		pcSecondCombat(t, g)
		draw("second combat", 1, team[:c.attackers]...)

		g = effectstest.NewCatalogGame(t)
		me = g.Seats[0]
		effectstest.PushDiesCreatureForTest(g, g.Seats[c.owner].ID, c.name, c.oracle, c.typeLine, 4, 4)
		team = nil
		for range c.attackers - 1 {
			team = append(team, effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2))
		}
		draw("one attacker short", 0, team...)
	}
}

func TestChampionsFromBeyondTriggersInEveryCombat(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushPermanentForTest(g, me.ID, "Champions from Beyond", pcChampions, "Enchantment")
	var team []uuid.UUID
	for range 8 {
		team = append(team, effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2))
	}
	fight := func(which string, want int) {
		effectstest.DeclareAttack(t, g, g.Seats[1].ID, team...)
		if effectstest.PendingOfKind(g, game.PendingChoiceTriggerOrder) != nil {
			effectstest.AnswerOpenOrderingIfAny(t, g, me.ID)
		}
		hand := me.Hand.Size()
		for range 2 {
			effectstest.PassPriorityAroundTable(t, g)
			if effectstest.ScryChoiceFor(g, me.ID) != nil {
				effectstest.AnswerScryKeepAll(t, g, me.ID)
			}
		}
		if got := me.Hand.Size() - hand; got != 1 {
			t.Errorf("%s: drew %d, want 1", which, got)
		}
		if p, _ := effectstest.PtOf(t, g, team[0]); p != want {
			t.Errorf("%s: a Bear has power %d, want %d", which, p, want)
		}
	}
	fight("first combat", 6)
	g.Seats[1].Life = 200
	pcSecondCombat(t, g)
	fight("second combat", 10)
}

func TestPathOfMettleCountsOnlyAttackersWithTheKeywords(t *testing.T) {
	for _, hasty := range []int{1, 2} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		path := effectstest.PushPermanentForTest(g, me.ID, "Path of Mettle", pcPathOfMettle, "Legendary Enchantment")
		var team []uuid.UUID
		for i := range 3 {
			id := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
			if i < hasty {
				g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, id).Keywords = []string{"vigilance"} })
			}
			team = append(team, id)
		}
		effectstest.DeclareAttack(t, g, g.Seats[1].ID, team...)
		if got, want := effectstest.TriggerOnStack(g, path) != nil, hasty >= 2; got != want {
			t.Errorf("%d attackers with a keyword: triggered %v, want %v", hasty, got, want)
		}
	}
}

// TestMirriLimitsBlocksOnlyInTheCombatSheAttackedIn: "this combat" ends with
// the combat (CR 511.3), so an extra one she sits out is not limited.
func TestMirriLimitsBlocksOnlyInTheCombatSheAttackedIn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mirri := effectstest.PushDiesCreatureForTest(g, me.ID, "Mirri, Weatherlight Duelist", effectstest.MirriWeatherlightDuelistOracle, "Legendary Creature — Cat Warrior", 3, 2)
	ogre := effectstest.PushVanillaCreature(g, me.ID, "Ogre", 4, 4)
	a := effectstest.PushVanillaCreature(g, opp.ID, "Bear A", 2, 2)
	b := effectstest.PushVanillaCreature(g, opp.ID, "Bear B", 2, 2)
	effectstest.DeclareAttack(t, g, opp.ID, mirri)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	double := func(attacker uuid.UUID) error {
		return g.DeclareBlockers([]game.BlockDeclaration{{Blocker: a, Attacker: attacker}, {Blocker: b, Attacker: attacker}})
	}
	if err := double(mirri); err == nil {
		t.Fatal("two blockers were accepted in the combat Mirri attacked in")
	}
	pcSecondCombat(t, g)
	effectstest.DeclareAttack(t, g, opp.ID, ogre)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := double(ogre); err != nil {
		t.Errorf("two blockers in the extra combat: %v", err)
	}
}

// --- #8882: the planeswalker being attacked --------------------------------

func TestDamageToThePlaneswalkerBeingAttacked(t *testing.T) {
	for _, c := range []struct{ name, oracle, typeLine string }{
		{"Raid Bombardment", "1734e777-d34a-4526-ae24-ef034f147cc5", "Enchantment"},
		{"Fathom Fleet Swordjack", "77828ebf-58d2-4aca-ae6f-0efa50d5d640", "Creature — Orc Pirate"},
	} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		attacker := effectstest.PushDiesCreatureForTest(g, me.ID, c.name, c.oracle, c.typeLine, 4, 3)
		if c.name == "Raid Bombardment" {
			attacker = effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
		} else {
			effectstest.PushArtifactToBattlefieldForTest(g, me.ID, "Relic", "Artifact", "")
		}
		walker := effectstest.PushWalkerForTest(g, opp.ID, "Test Walker", "", 5)
		life := opp.Life
		effectstest.DeclareAttack(t, g, walker, attacker)
		effectstest.PassPriorityAroundTable(t, g)
		if n := effectstest.LoyaltyCount(g, walker); n != 4 {
			t.Errorf("%s: the planeswalker has %d loyalty, want 4", c.name, n)
		}
		if opp.Life != life {
			t.Errorf("%s: the player took %d", c.name, life-opp.Life)
		}
	}
}

// --- #8881: Adeline's Humans choose player or planeswalker -----------------

func TestAdelineHumanMayAttackAPlaneswalker(t *testing.T) {
	for _, atWalker := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		adeline := effectstest.PushDiesCreatureForTest(g, me.ID, "Adeline, Resplendent Cathar", pcAdeline, "Legendary Creature — Human Knight", 0, 4)
		walker := effectstest.PushWalkerForTest(g, opp.ID, "Test Walker", "", 5)
		effectstest.DeclareAttack(t, g, g.Seats[2].ID, adeline)
		effectstest.PassPriorityAroundTable(t, g)
		if effectstest.PayAmountPrompt(g, me.ID) == nil {
			t.Fatal("Adeline's controller was not asked what the Human attacks")
		}
		skip := 0
		if atWalker {
			skip = 1
		}
		effectstest.AnswerAttackSplit(t, g, me, skip)
		var at []uuid.UUID
		for _, h := range effectstest.TokensNamed(g, "Human") {
			if !h.Tapped {
				t.Error("a Human entered untapped")
			}
			at = append(at, h.AttackingTarget)
		}
		want := opp.ID
		if atWalker {
			want = walker
		}
		if len(at) != 3 || !slices.Contains(at, want) || !slices.Contains(at, g.Seats[2].ID) || !slices.Contains(at, g.Seats[3].ID) {
			t.Errorf("planeswalker chosen %v: Humans attack %v, want one each at %s and the other two players", atWalker, at, want)
		}
	}
}

func TestAdelineAsksNothingWithoutAPlaneswalker(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	adeline := effectstest.PushDiesCreatureForTest(g, me.ID, "Adeline, Resplendent Cathar", pcAdeline, "Legendary Creature — Human Knight", 0, 4)
	effectstest.DeclareAttack(t, g, g.Seats[1].ID, adeline)
	effectstest.PassPriorityAroundTable(t, g)
	if len(g.PendingChoices) != 0 {
		t.Errorf("asked %+v with no planeswalker to choose", g.PendingChoices)
	}
	if n := effectstest.CountTokensControlled(g, me.ID, "Human"); n != 3 {
		t.Errorf("%d Humans, want 3", n)
	}
}

// --- #8878: "gains haste" is not part of the copy --------------------------

// pcGainedHaste checks the one token named `name`: it has haste, and a token
// copy of it does not.
func pcGainedHaste(t *testing.T, g *game.Game, card, name string) {
	t.Helper()
	toks := effectstest.TokensNamed(g, name)
	if len(toks) != 1 {
		t.Fatalf("%s: %d tokens, want 1", card, len(toks))
	}
	if !effectstest.EffectiveAbilitiesContain(t, g, toks[0].InstanceID, "haste") {
		t.Errorf("%s: the token has no haste", card)
	}
	g.WithWriteLock(func() {
		tmpl, ok := effects.TokenCopyTemplate(g, toks[0].InstanceID)
		if !ok {
			t.Fatalf("%s: the token can't be copied", card)
		}
		if slices.Contains(tmpl.Keywords, "haste") {
			t.Errorf("%s: a copy of the token would have haste too", card)
		}
	})
}

func TestHelmOfTheHostTokenGainsHasteButItsCopiesDoNot(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	helm := effectstest.PushPermanentForTest(g, me.ID, "Helm of the Host", pcHelm, "Legendary Artifact — Equipment")
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	effectstest.AttachForTest(t, g, helm, bear)
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.PassPriorityAroundTable(t, g)
	pcGainedHaste(t, g, "Helm of the Host", "Bear")
	// It is indefinite (the ruling): still there on the next turn.
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	pcGainedHaste(t, g, "Helm of the Host, a turn later", "Bear")
}

func TestHelmOfTheHostLeavingInResponse(t *testing.T) {
	for _, c := range []struct {
		name       string
		helm, bear bool
		want       int
	}{
		{"Helm leaves", true, false, 1},
		{"the creature leaves", false, true, 0},
		{"Helm leaves, then the creature", true, true, 1},
	} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		helm := effectstest.PushPermanentForTest(g, me.ID, "Helm of the Host", pcHelm, "Legendary Artifact — Equipment")
		bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
		effectstest.AttachForTest(t, g, helm, bear)
		effectstest.AdvanceTo(t, g, game.StepBeginCombat)
		if c.helm {
			pcLeave(t, g, helm)
		}
		if c.bear {
			pcLeave(t, g, bear)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if n := len(effectstest.TokensNamed(g, "Bear")); n != c.want {
			t.Errorf("%s: %d tokens, want %d (the 2018-04-27 ruling)", c.name, n, c.want)
		}
	}
}

func TestMechanizedProductionLeavingInResponseStillCopies(t *testing.T) {
	for _, auraLeaves := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[1]
		aura := effectstest.PushPermanentForTest(g, me.ID, "Mechanized Production", pcMechanized, "Enchantment — Aura")
		relic := effectstest.PushArtifactToBattlefieldForTest(g, me.ID, "Relic", "Artifact", "")
		effectstest.AttachForTest(t, g, aura, relic)
		effectstest.AdvanceToUpkeepOf(t, g, 1)
		want := 1
		if auraLeaves {
			pcLeave(t, g, aura)
		} else {
			pcLeave(t, g, relic)
			want = 0
		}
		effectstest.PassPriorityAroundTable(t, g)
		if n := len(effectstest.TokensNamed(g, "Relic")); n != want {
			t.Errorf("Aura leaves %v: %d copies, want %d", auraLeaves, n, want)
		}
	}
}

func TestOtherTokensThatGainHaste(t *testing.T) {
	t.Run("Mimic Vat", func(t *testing.T) {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		vat := effectstest.PushPermanentForTest(g, me.ID, "Mimic Vat", pcVat, "Artifact")
		bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
		g.WithWriteLock(func() {
			if err := g.DestroyPermanentForEffect(bear); err != nil {
				t.Fatal(err)
			}
		})
		g.RunStateChecksForTest()
		effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
		effectstest.FloatMana(t, g, me, "{C}{C}{C}")
		if err := g.ActivateCatalogAbility(me.ID, vat, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
			t.Fatal(err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		pcGainedHaste(t, g, "Mimic Vat", "Bear")
		effectstest.AdvanceToEndStepOf(t, g, 0)
		effectstest.PassPriorityAroundTable(t, g)
		if n := len(effectstest.TokensNamed(g, "Bear")); n != 0 {
			t.Errorf("%d tokens after the end step, want 0", n)
		}
	})
	t.Run("Rionya, Fire Dancer", func(t *testing.T) {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.PushDiesCreatureForTest(g, me.ID, "Rionya, Fire Dancer", pcRionya, "Legendary Creature — Human Wizard", 3, 4)
		bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
		effectstest.AdvanceTo(t, g, game.StepBeginCombat)
		effectstest.PickCard(t, g, me.ID, bear)
		effectstest.PassPriorityAroundTable(t, g)
		pcGainedHaste(t, g, "Rionya, Fire Dancer", "Bear")
	})
	t.Run("Determined Iteration", func(t *testing.T) {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.PushPermanentForTest(g, me.ID, "Determined Iteration", pcIteration, "Enchantment")
		seed := effectstest.PushToken(g, me.ID, game.Card{Name: "Soldier", TypeLine: "Token Creature — Soldier", Power: 1, Toughness: 1})
		effectstest.AdvanceTo(t, g, game.StepBeginCombat)
		effectstest.PassPriorityAroundTable(t, g)
		pcLeave(t, g, seed)
		pcGainedHaste(t, g, "Determined Iteration", "Soldier")
		effectstest.AdvanceToEndStepOf(t, g, 0)
		effectstest.PassPriorityAroundTable(t, g)
		if n := len(effectstest.TokensNamed(g, "Soldier")); n != 0 {
			t.Errorf("%d tokens after the end step, want 0", n)
		}
	})
}
