package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f081_test.go — gap7 batch f081 (#6479). Each test plays the real
// catalog entry and asserts what its text says.

const (
	f081AmateurAuteur   = "38e36eb0-f3a9-42d7-9223-417d23e434fa"
	f081BeastInShow     = "4c7f54be-70f6-4fc4-b1e0-e46766c37d01"
	f081CrowStorm       = "7708e07d-21eb-4d90-910a-7cc1d4889b88"
	f081CuriousKillbot  = "d9cf6215-95fc-4058-97b0-14751d1c949e"
	f081Delighted       = "9881b8b6-2e0a-492e-a1d1-40a087158784"
	f081Vegas           = "062568d1-e948-4ad7-8132-a2594827c443"
	f081YouAndOoze      = "cc51796f-e29c-4aa2-a12c-faf8493ccc42"
	f081ZimonesHomework = "6998608e-a9bd-48a5-bca3-665dbb0acd7e"
)

func TestF081EveryCardIsRegisteredFull(t *testing.T) {
	for _, id := range []string{f081AmateurAuteur, f081BeastInShow, f081CrowStorm, f081CuriousKillbot,
		f081Delighted, f081Vegas, f081YouAndOoze, f081ZimonesHomework} {
		s, ok := effects.Lookup(id)
		if !ok {
			t.Errorf("%s is not registered", id)
			continue
		}
		if s.Completeness != effects.CompletenessFull {
			t.Errorf("%s is %v, want Full", s.Name, s.Completeness)
		}
	}
}

func TestF081AmateurAuteurDestroysAnEnchantment(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SeatsForCombat(g)
	auteur := effectstest.PushCatalogPermanent(g, me.ID, "Amateur Auteur", "Creature — Human", f081AmateurAuteur, false)
	ench := effectstest.PushCatalogPermanent(g, opp.ID, "Test Enchantment", "Enchantment", "", false)
	bear := effectstest.PushCatalogPermanent(g, opp.ID, "Test Bear", "Creature — Bear", "", false)

	// A creature is not a legal target.
	if err := g.ActivateCatalogAbility(me.ID, auteur, 0, game.ActivateAbilityParams{
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}}}); err == nil {
		t.Fatal("a creature must not be a legal target for \"destroy target enchantment\"")
	}
	effectstest.P7Activate(t, g, me, auteur, 0, game.ActivateAbilityParams{
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: ench}}})
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.ZoneOf(g, ench); got != game.ZoneGraveyard {
		t.Errorf("the enchantment is in %v, want the graveyard", got)
	}
	if got := effectstest.ZoneOf(g, auteur); got != game.ZoneGraveyard {
		t.Errorf("the sacrificed Auteur is in %v, want the graveyard", got)
	}
}

func TestF081BeastInShowTramples(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	id := effectstest.PushCatalogPermanent(g, me.ID, "Beast in Show", "Creature — Beast", f081BeastInShow, false)
	c := effectstest.BattlefieldCardFor(g, id)
	if c == nil || !game.HasKeyword(c, "trample") {
		t.Fatalf("Beast in Show has trample: %+v", c)
	}
}

func TestF081CrowStormMakesAStormCrowPerCopy(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	cast := func() {
		t.Helper()
		effectstest.FillPoolColored(me, "U", 3)
		effectstest.P1g2Cast(t, g, "Crow Storm", "Sorcery", f081CrowStorm, "{2}{U}", game.CastSpellParams{})
		effectstest.PassPriorityAroundTable(t, g)
	}
	cast()
	if n := effectstest.CountBattlefieldNamed(g, me.ID, "Storm Crow"); n != 1 {
		t.Fatalf("with no earlier spell, one Storm Crow: %d", n)
	}
	cast()
	// Storm copies it once for the spell cast before it: two more.
	if n := effectstest.CountBattlefieldNamed(g, me.ID, "Storm Crow"); n != 3 {
		t.Errorf("the storm copy makes a second Storm Crow: %d, want 3", n)
	}
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Storm Crow" && (c.Power != 1 || c.Toughness != 2 || !game.HasKeyword(&c, "flying")) {
			t.Errorf("Storm Crow is a 1/2 flyer: %+v", c)
		}
	}
}

func TestF081YouAndOozeArmyCountsCreatureTypesButNotChangelings(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SeatsForCombat(g)
	for _, c := range []game.Card{
		{Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID},
		{Name: "Elf Warrior", TypeLine: "Creature — Elf Warrior", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID},
		{Name: "Another Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: opp.ID, Controller: opp.ID},
		{Name: "Human", TypeLine: "Creature — Human", Power: 1, Toughness: 1, Owner: opp.ID, Controller: opp.ID},
		{Name: "Shapeshifter", TypeLine: "Creature — Shapeshifter", Power: 1, Toughness: 1, Keywords: []string{"changeling"}, Owner: opp.ID, Controller: opp.ID},
	} {
		c.InstanceID = uuid.New()
		effectstest.PushBattlefieldCardWithTimestamp(g, c)
	}
	effectstest.FillPoolColored(me, "G", 4)
	effectstest.P1g2Cast(t, g, "You and Ooze Army?", "Sorcery", f081YouAndOoze, "{3}{G}", game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	var army *game.Card
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].HasSubtype("Army") {
			army = &g.Battlefield.Cards[i]
		}
	}
	if army == nil {
		t.Fatal("no Army was created")
	}
	if !army.HasSubtype("Ooze") {
		t.Error("the Army is an Ooze")
	}
	// Bear, Elf, Warrior, Human: four types; the changeling's every type is not counted.
	if n := army.Counters[game.CounterPlusOne]; n != 4 {
		t.Errorf("four +1/+1 counters, got %d", n)
	}
}

func f081ZimoneAtEndStep(t *testing.T, life int) (g *game.Game, me *game.Player, ally uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me = g.Seats[seat]
	effectstest.PushCatalogPermanent(g, me.ID, "Zimone's Homework", "Enchantment", f081ZimonesHomework, false)
	ally = effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Level Bear", TypeLine: "Creature — Bear",
		Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	me.Life = life
	effectstest.AdvanceToEndStepOf(t, g, seat)
	effectstest.PassPriorityAroundTable(t, g)
	return g, me, ally
}

func TestF081ZimonesHomeworkOnlyTriggersOnTheLazyCaterersSequence(t *testing.T) {
	// 5 is a Fibonacci number but not on the lazy caterer's sequence (1, 2, 4, 7, 11, 16, ...).
	g, me, ally := f081ZimoneAtEndStep(t, 5)
	if n := effectstest.CountBattlefieldNamed(g, me.ID, "Food"); n != 0 {
		t.Errorf("life 5: no Food, got %d", n)
	}
	if n := effectstest.CountBattlefieldNamed(g, me.ID, "Fractal"); n != 0 {
		t.Errorf("life 5: the Fibonacci sentence is not reached without the intervening if, got %d Fractals", n)
	}
	if c := effectstest.BattlefieldCardFor(g, ally); c == nil || c.Counters[game.CounterPlusOne] != 0 {
		t.Errorf("life 5: no counters %+v", c)
	}
}

func TestF081ZimonesHomeworkLife7IsFoodOnly(t *testing.T) {
	g, me, ally := f081ZimoneAtEndStep(t, 7)
	if n := effectstest.CountBattlefieldNamed(g, me.ID, "Food"); n != 1 {
		t.Errorf("life 7: one Food, got %d", n)
	}
	if n := effectstest.CountBattlefieldNamed(g, me.ID, "Fractal"); n != 0 {
		t.Errorf("life 7 is not Fibonacci: %d Fractals", n)
	}
	if c := effectstest.BattlefieldCardFor(g, ally); c == nil || c.Counters[game.CounterPlusOne] != 0 {
		t.Errorf("life 7 is not square: %+v", c)
	}
}

func TestF081ZimonesHomeworkLife2IsFoodAndAFractal(t *testing.T) {
	g, me, ally := f081ZimoneAtEndStep(t, 2)
	if n := effectstest.CountBattlefieldNamed(g, me.ID, "Food"); n != 1 {
		t.Errorf("life 2: one Food, got %d", n)
	}
	fractal := effectstest.FindBattlefieldByName(g, "Fractal")
	if fractal == uuid.Nil {
		t.Fatal("life 2 is a Fibonacci number: a Fractal")
	}
	if n := effectstest.CounterCount(g, fractal, game.CounterPlusOne); n != 1 {
		t.Errorf("the Fractal gets a +1/+1 counter: %d", n)
	}
	if c := effectstest.BattlefieldCardFor(g, ally); c == nil || c.Counters[game.CounterPlusOne] != 0 {
		t.Errorf("a Bear is not a Fractal: %+v", c)
	}
}

func TestF081ZimonesHomeworkLife4IsFoodAndSquares(t *testing.T) {
	g, me, ally := f081ZimoneAtEndStep(t, 4)
	if n := effectstest.CountBattlefieldNamed(g, me.ID, "Food"); n != 1 {
		t.Errorf("life 4: one Food, got %d", n)
	}
	if n := effectstest.CountBattlefieldNamed(g, me.ID, "Fractal"); n != 0 {
		t.Errorf("life 4 is not Fibonacci: %d Fractals", n)
	}
	if n := effectstest.CounterCount(g, ally, game.CounterPlusOne); n != 3 {
		t.Errorf("life 4 is square: the 2/2 gets three counters, got %d", n)
	}
}

func TestF081ZimonesHomeworkLife1DoesAllThree(t *testing.T) {
	g, me, ally := f081ZimoneAtEndStep(t, 1)
	if n := effectstest.CountBattlefieldNamed(g, me.ID, "Food"); n != 1 {
		t.Errorf("one Food, got %d", n)
	}
	fractal := effectstest.FindBattlefieldByName(g, "Fractal")
	if fractal == uuid.Nil {
		t.Fatal("a Fractal")
	}
	// +1 from the Fibonacci sentence, then +3 as it is a 1/1 when the square sentence resolves.
	if n := effectstest.CounterCount(g, fractal, game.CounterPlusOne); n != 4 {
		t.Errorf("the Fractal has 1 + 3 counters, got %d", n)
	}
	if n := effectstest.CounterCount(g, ally, game.CounterPlusOne); n != 3 {
		t.Errorf("the 2/2 Bear gets three counters, got %d", n)
	}
}

func f081Vegas2(t *testing.T) (g *game.Game, seat int, me *game.Player, vegas uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	seat = g.Turn.ActiveSeat
	me = g.Seats[seat]
	vegas = effectstest.PushCatalogPermanent(g, me.ID, "Yet Another Night in Vegas", "Enchantment", f081Vegas, false)
	// A creature on the table keeps "Cause trouble" (it needs a target) on offer.
	effectstest.B12Creature(g, me.ID, "Filler Golem", "Creature — Golem", 1, 1)
	return
}

func TestF081VegasGoToBedSacrificesIt(t *testing.T) {
	g, seat, me, vegas := f081Vegas2(t)
	effectstest.AdvanceToStepOf(t, g, (seat+1)%4, game.StepUpkeep)
	effectstest.AdvanceToStepOf(t, g, seat, game.StepUpkeep)
	effectstest.ChooseModeNow(t, g, me.ID, []int{0, 1, 2, 3, 4}, 4)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.ZoneOf(g, vegas); got != game.ZoneGraveyard {
		t.Errorf("Go to bed: the enchantment is in %v", got)
	}
}

func TestF081VegasResetMakesEveryModeAvailableAgain(t *testing.T) {
	g, seat, me, vegas := f081Vegas2(t)
	next := func() {
		t.Helper()
		effectstest.AdvanceToStepOf(t, g, (seat+1)%4, game.StepUpkeep)
		effectstest.AdvanceToStepOf(t, g, seat, game.StepUpkeep)
	}
	next()
	life := me.Life
	effectstest.ChooseModeNow(t, g, me.ID, []int{0, 1, 2, 3, 4}, 3)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life-5 {
		t.Errorf("I'm fine! loses 5 life: %d → %d", life, me.Life)
	}
	next()
	// Reset forgot "I'm fine!" itself too: all five are on offer again.
	effectstest.ChooseModeNow(t, g, me.ID, []int{0, 1, 2, 3, 4}, 0)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.RfmaAnswerSurveil(t, g, me)
	next()
	effectstest.ChooseModeNow(t, g, me.ID, []int{1, 2, 3, 4}, 4)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.ZoneOf(g, vegas); got != game.ZoneGraveyard {
		t.Errorf("sacrificed: %v", got)
	}
}

func TestF081VegasGetLostExilesACreatureOfEachPlayerUntilItLeaves(t *testing.T) {
	g, seat, me, vegas := f081Vegas2(t)
	opp := g.Seats[(seat+1)%4]
	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	spare := effectstest.B12Creature(g, opp.ID, "Their Other Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToStepOf(t, g, (seat+1)%4, game.StepUpkeep)
	effectstest.AdvanceToStepOf(t, g, seat, game.StepUpkeep)
	effectstest.ChooseModeNow(t, g, me.ID, []int{0, 1, 2, 3, 4}, 2)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, mine)
	effectstest.AnswerChooseCards(t, g, opp.ID, theirs)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.ZoneOf(g, mine); got != game.ZoneExile {
		t.Errorf("my Bear is in %v, want exile", got)
	}
	if got := effectstest.ZoneOf(g, theirs); got != game.ZoneExile {
		t.Errorf("their chosen Bear is in %v, want exile", got)
	}
	if got := effectstest.ZoneOf(g, spare); got != game.ZoneBattlefield {
		t.Errorf("their other Bear stays: %v", got)
	}
	// Next upkeep: Go to bed. The enchantment leaves; both creatures return.
	effectstest.AdvanceToStepOf(t, g, (seat+1)%4, game.StepUpkeep)
	effectstest.AdvanceToStepOf(t, g, seat, game.StepUpkeep)
	effectstest.ChooseModeNow(t, g, me.ID, []int{0, 1, 3, 4}, 4)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.ZoneOf(g, vegas); got != game.ZoneGraveyard {
		t.Fatalf("the enchantment is in %v", got)
	}
	if n := effectstest.CountBattlefieldNamed(g, me.ID, "My Bear"); n != 1 {
		t.Errorf("my Bear returns: %d", n)
	}
	if n := effectstest.CountBattlefieldNamed(g, opp.ID, "Their Bear"); n != 1 {
		t.Errorf("their Bear returns under its owner's control: %d", n)
	}
}

func TestF081VegasCauseTroubleGivesPlusOneAndMenace(t *testing.T) {
	g, seat, me, _ := f081Vegas2(t)
	bear := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToStepOf(t, g, (seat+1)%4, game.StepUpkeep)
	effectstest.AdvanceToStepOf(t, g, seat, game.StepUpkeep)
	effectstest.ChooseModeNow(t, g, me.ID, []int{0, 1, 2, 3, 4}, 1)
	effectstest.PickCard(t, g, me.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.BattlefieldCardFor(g, bear)
	if c == nil || c.CurrentPower() != 3 || c.CurrentToughness() != 2 || !game.HasKeyword(c, "menace") {
		t.Errorf("the Bear is a 3/2 with menace: %+v", c)
	}
}
