package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_evolve_8648_test.go — #8648: evolve (CR 702.100a)
// declares its footprint in the engine's keyed-body table, so an evolve
// trigger beside one that changes neither creature it compares goes on
// with no prompt, and still asks where the order can change whether the
// counter lands.

const (
	elvishVisionaryOracle = "c6a3a882-a127-4590-93d7-679ef4313efe"
	loporritScoutOracle   = "24630190-a630-4dd3-a8f7-82f129c881e3"
)

func TestEvolveDeclaresAFootprint(t *testing.T) {
	steps := game.KeyedBodyFootprint("evolve/grow")
	if len(steps) != 1 || steps[0].Kind != game.FootprintEvolve {
		t.Fatalf(`"evolve/grow" declares %+v, want one FootprintEvolve step`, steps)
	}
}

// The 9400304 t14 shape: a creature with an ETB draw enters beside an
// evolver. The draw changes neither creature.
func TestEvolveBesideTheEnteringCreaturesDrawDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	raptor := effectstest.PushEvolveCreature(g, me.ID, "Cloudfin Raptor", 0, 1)
	hand := me.Hand.Size()

	effectstest.EnterFromHand(t, g, me.ID, "Elvish Visionary", "Creature — Elf Shaman", elvishVisionaryOracle)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("evolve beside Elvish Visionary's draw asked: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if n := effectstest.PlusOnes(g, raptor); n != 1 {
		t.Errorf("the evolver has %d +1/+1 counters, want 1", n)
	}
	if got := me.Hand.Size(); got != hand+1 {
		t.Errorf("hand %d → %d, want one card drawn (the Visionary left it)", hand, got)
	}
}

// The 9400304 t12 shape: two evolvers grow off one creature entering.
// Each counter lands on its own evolver, which the other doesn't compare.
func TestTwoEvolversGrowingOffOneCreatureDoNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat].ID
	a := effectstest.PushEvolveCreature(g, me, "Cloudfin Raptor", 0, 1)
	b := effectstest.PushEvolveCreature(g, me, "Shambleshark", 1, 1)

	effectstest.EnterCreature(t, g, me, "Grizzly Bears", 2, 2)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("two evolvers off one entering creature asked: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	for _, id := range []uuid.UUID{a, b} {
		if n := effectstest.PlusOnes(g, id); n != 1 {
			t.Errorf("evolver %s has %d +1/+1 counters, want 1", id, n)
		}
	}
}

// The 9400300 t14 shape: another permanent's trigger pumps itself, a third
// creature, as the evolver's trigger waits.
func TestEvolveBesideAPumpOfAThirdCreatureDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat].ID
	raptor := effectstest.PushEvolveCreature(g, me, "Cloudfin Raptor", 0, 1)
	effectstest.PushCatalogPermanent(g, me, "Loporrit Scout", "Creature — Rabbit Scout", loporritScoutOracle, false)
	effectstest.SettleWithoutPrompts(t, g)

	effectstest.EnterCreature(t, g, me, "Grizzly Bears", 2, 2)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("evolve beside Loporrit Scout's pump of itself asked: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if n := effectstest.PlusOnes(g, raptor); n != 1 {
		t.Errorf("the evolver has %d +1/+1 counters, want 1", n)
	}
}

// The evolver pumps itself as the same creature enters: the pump first
// can make the comparison fail (CR 603.4), so the order shows.
func TestEvolveBesideAPumpOfTheEvolverStillAsks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat].ID
	effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Loporrit Scout", TypeLine: "Creature — Rabbit Scout", OracleID: loporritScoutOracle,
		Power: 1, Toughness: 1, Keywords: []string{game.KeywordEvolve}, Owner: me, Controller: me,
	})
	effectstest.SettleWithoutPrompts(t, g)

	effectstest.EnterCreature(t, g, me, "Grizzly Bears", 2, 2)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
		t.Fatal("evolve beside a pump of the evolver itself did not ask")
	}
}

const zinniaOracle = "d8c16a3a-dd9d-410c-a5d5-06339a89970f"

// The 9400304 t12 board: Zinnia, Valley's Voice's +X/+0 changes only
// Zinnia's power, so it can't change what either evolve trigger compares.
func TestTwoEvolversBesideZinniaDoNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat].ID
	effectstest.PushCatalogPermanent(g, me, "Zinnia, Valley's Voice", "Legendary Creature — Bird Bard", zinniaOracle, false)
	a := effectstest.PushEvolveCreature(g, me, "Cloudfin Raptor", 0, 1)
	b := effectstest.PushEvolveCreature(g, me, "Shambleshark", 1, 1)
	effectstest.SettleWithoutPrompts(t, g)

	effectstest.EnterCreature(t, g, me, "Grizzly Bears", 2, 2)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("two evolvers beside Zinnia asked: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	for _, id := range []uuid.UUID{a, b} {
		if n := effectstest.PlusOnes(g, id); n != 1 {
			t.Errorf("evolver %s has %d +1/+1 counters, want 1", id, n)
		}
	}
}

// Zinnia evolving herself is one of the creatures compared: her static
// is weighed again, and the batch asks.
func TestAnEvolvingZinniaBesideAnotherEvolverStillAsks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat].ID
	effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Zinnia, Valley's Voice", TypeLine: "Legendary Creature — Bird Bard", OracleID: zinniaOracle,
		Power: 0, Toughness: 1, Keywords: []string{game.KeywordEvolve}, Owner: me, Controller: me,
	})
	effectstest.PushEvolveCreature(g, me, "Cloudfin Raptor", 0, 1)
	effectstest.SettleWithoutPrompts(t, g)

	effectstest.EnterCreature(t, g, me, "Grizzly Bears", 2, 2)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
		t.Fatal("an evolving Zinnia beside another evolver did not ask")
	}
}
