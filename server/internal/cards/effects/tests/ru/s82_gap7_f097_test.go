package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f097_test.go — GAP7 batch f097 (#6479): Alchemy cards.

const (
	f097Citystalker = "d4b9f9c2-f78e-4f1f-b189-81c84a9013a9"
	f097PatientZero = "d53ce3fd-5929-448b-90b4-ed90b3a9ca75"
	f097Blast       = "794e1dcb-aa64-4824-8d7b-0c65fc3afa13"
	f097Melee       = "d9233055-44d3-49ee-8926-ced8e042f043"
)

func TestF097CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f097Citystalker: "Citystalker Connoisseur", f097PatientZero: "Patient Zero", f097Blast: "Electrostatic Blast", f097Melee: "Case of the Market Melee",
	} {
		effectstest.StdRegisteredFull(t, oracle, name)
	}
}

func f097Hand(p *game.Player, name, typeLine, cost string) uuid.UUID {
	id := uuid.New()
	p.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: cost, Owner: p.ID, Controller: p.ID})
	return id
}

func TestF097CitystalkerOffersOnlyTheGreatestNonlandCardsAndMakesABlood(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	opp.Hand.Cards = nil
	f097Hand(opp, "Forest", "Basic Land — Forest", "")
	small := f097Hand(opp, "Bear", "Creature — Bear", "{1}{G}")
	bigA := f097Hand(opp, "Giant", "Creature — Giant", "{4}{R}")
	bigB := f097Hand(opp, "Wurm", "Creature — Wurm", "{3}{G}{G}")
	effectstest.CastCatalogSpell(t, g, "Citystalker Connoisseur", "Creature — Vampire", f097Citystalker, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PickTriggerTargetPlayer(t, g, me.ID, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.DiscardChoiceFor(g, opp.ID)
	if c == nil {
		t.Fatal("the opponent was not asked to discard")
	}
	if len(c.ChooseCards) != 2 {
		t.Fatalf("offered %d cards, want the two nonland cards of mana value 5 and 5", len(c.ChooseCards))
	}
	effectstest.AnswerDiscard(t, g, opp.ID, bigB)
	if opp.Hand.Contains(bigB) || !opp.Hand.Contains(bigA) || !opp.Hand.Contains(small) {
		t.Error("exactly the chosen greatest-mana-value card should have been discarded")
	}
	if effects.VowB04BloodTokensControlledBy(g, me.ID) != 1 {
		t.Error("no Blood token was created")
	}
}

func TestF097CitystalkerWithOnlyLandsDiscardsNothingButMakesABlood(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	opp.Hand.Cards = nil
	f097Hand(opp, "Forest", "Basic Land — Forest", "")
	effectstest.CastCatalogSpell(t, g, "Citystalker Connoisseur", "Creature — Vampire", f097Citystalker, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PickTriggerTargetPlayer(t, g, me.ID, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.DiscardChoiceFor(g, opp.ID) != nil || opp.Hand.Size() != 1 {
		t.Error("a hand of lands has no card to discard")
	}
	if effects.VowB04BloodTokensControlledBy(g, me.ID) != 1 {
		t.Error("no Blood token was created")
	}
}

func TestF097PatientZeroKeepsOpponentsCreaturesDamagedThroughCleanup(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.ApaPush(g, me.ID, me.ID, effectstest.ApaCreature("Patient Zero", f097PatientZero, 2, 2))
	mine := effectstest.Pr7Creature(g, me.ID, "Mine", 1, "G")
	theirs := effectstest.Pr7Creature(g, opp.ID, "Theirs", 1, "R")
	src := effectstest.Pr7Creature(g, opp.ID, "Pinger", 1, "R")
	effectstest.Pr6Damage(t, g, src, mine, 1)
	effectstest.Pr6Damage(t, g, src, theirs, 2)
	effectstest.EndTurn(t, g)
	if got := effectstest.Pr6Marked(g, theirs); got != 2 {
		t.Errorf("an opponent's creature kept %d damage, want 2", got)
	}
	if got := effectstest.Pr6Marked(g, mine); got != 0 {
		t.Errorf("Patient Zero's controller's creature kept %d damage, want 0", got)
	}
}

func TestF097WithoutPatientZeroDamageIsRemoved(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	theirs := effectstest.Pr7Creature(g, opp.ID, "Theirs", 1, "R")
	effectstest.Pr6Damage(t, g, theirs, theirs, 2)
	effectstest.EndTurn(t, g)
	if got := effectstest.Pr6Marked(g, theirs); got != 0 {
		t.Errorf("damage stayed (%d) with no Patient Zero", got)
	}
}

func f097Boons(p *game.Player) int {
	if p.Emblems == nil {
		return 0
	}
	return len(p.Emblems.Cards)
}

func f097Cast(t *testing.T, g *game.Game, name, typeLine string) uuid.UUID {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: "{1}",
		Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast %s: %v", name, err)
	}
	return id
}

func TestF097ElectrostaticBlastDamagesAndLeavesABoonThatExilesThreeOnceForAnInstant(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	life := opp.Life
	effectstest.CastCatalogSpell(t, g, "Electrostatic Blast", "Instant", f097Blast,
		[]game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-2 {
		t.Errorf("life %d, want %d", opp.Life, life-2)
	}
	if f097Boons(me) != 1 {
		t.Fatalf("%d boons, want 1", f097Boons(me))
	}
	lib := len(me.Library.Cards)
	exiled := len(g.Exile.Cards)
	f097Cast(t, g, "Shock Stand-in", "Instant")
	effectstest.PassPriorityAroundTable(t, g)
	if got := len(me.Library.Cards); got != lib-3 {
		t.Errorf("library %d, want %d: the boon exiles three cards", got, lib-3)
	}
	if got := len(g.Exile.Cards) - exiled; got != 3 {
		t.Errorf("%d cards exiled, want 3", got)
	}
	if f097Boons(me) != 0 {
		t.Error("the boon should be spent")
	}
	f097Cast(t, g, "Second Stand-in", "Sorcery")
	effectstest.PassPriorityAroundTable(t, g)
	if got := len(me.Library.Cards); got != lib-3 {
		t.Errorf("a second spell exiled more cards (library %d)", got)
	}
}

func TestF097MarketMeleePingsKeepsDamageAndSolvesWithThreeDamagedCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	a := effectstest.Pr7Creature(g, opp.ID, "A", 1, "R")
	b := effectstest.Pr7Creature(g, opp.ID, "B", 1, "R")
	c := effectstest.Pr7Creature(g, me.ID, "C", 1, "R")
	effectstest.AdvanceToMain(t, g)
	life := opp.Life
	id := effectstest.CastCatalogSpell(t, g, "Case of the Market Melee", "Enchantment — Case", f097Melee, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PickTriggerTargetPlayer(t, g, me.ID, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-1 {
		t.Errorf("life %d, want %d: the enters trigger deals 1", opp.Life, life-1)
	}
	if effectstest.IsSolved(g, id) {
		t.Fatal("solved with no damaged creature")
	}
	effectstest.Pr6Damage(t, g, a, a, 1)
	effectstest.Pr6Damage(t, g, b, b, 1)
	effectstest.Pr6Damage(t, g, c, c, 1)
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.IsSolved(g, id) {
		t.Error("not solved with three damaged creatures")
	}
	effectstest.EndTurn(t, g)
	if effectstest.Pr6Marked(g, c) != 1 || effectstest.Pr6Marked(g, a) != 1 {
		t.Error("damage was removed from creatures during cleanup")
	}
}
