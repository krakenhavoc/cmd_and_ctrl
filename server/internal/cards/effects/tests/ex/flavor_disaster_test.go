package testsex

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// flavor_disaster_test.go — #5465: negamorph and "When Flavor Disaster
// enters the battlefield or when it's turned face up, target creature gets
// +X/+X until end of turn, where X is Flavor Disaster's power."

const oracleFlavorDisaster = "32c9411f-141d-4d35-9042-a9a0868351a1"

const flavorDisasterType = "Enchantment Creature — Elemental Pirate"

func flavorDisasterCounters(t *testing.T, g *game.Game, id uuid.UUID) int {
	t.Helper()
	return effectstest.FindCardAnywhere(t, g, id).Counters["-1/-1"]
}

// TestFlavorDisasterNegamorphPutsAMinusCounterAndPumpsByItsPower — cast
// face down for {3}, turned up for {1}{G}: a -1/-1 counter goes on as it
// turns, and the trigger pumps the target by the 3 power it then has.
func TestFlavorDisasterNegamorphPutsAMinusCounterAndPumpsByItsPower(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.SeedBear(g, me.ID)
	id := effectstest.S36CastFaceDown(t, g, "Flavor Disaster", flavorDisasterType, oracleFlavorDisaster, "negamorph", 4, 3)
	if p, tg := effectstest.MkmB1PT(t, g, id); p != 2 || tg != 2 {
		t.Fatalf("face down it is %d/%d, want 2/2", p, tg)
	}
	if n := flavorDisasterCounters(t, g, id); n != 0 {
		t.Fatalf("face down it has %d -1/-1 counters", n)
	}
	effectstest.MkmB1TurnFaceUp(t, g, me, id, "G", "C")
	if n := flavorDisasterCounters(t, g, id); n != 1 {
		t.Fatalf("turned up by its negamorph cost it has %d -1/-1 counters, want 1", n)
	}
	if p, tg := effectstest.MkmB1PT(t, g, id); p != 3 || tg != 2 {
		t.Fatalf("turned up it is %d/%d, want 3/2", p, tg)
	}
	effectstest.AnswerPickTargetIfOpen(t, g, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if p, tg := effectstest.MkmB1PT(t, g, bear); p != 5 || tg != 5 {
		t.Fatalf("the target is %d/%d, want 5/5 (+3/+3)", p, tg)
	}
}

// TestFlavorDisasterEntersFaceUpAndPumpsByFour — cast for its mana cost,
// it is a 4/3 with no counter and its enters trigger gives +4/+4.
func TestFlavorDisasterEntersFaceUpAndPumpsByFour(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.SeedBear(g, me.ID)
	id, err := effectstest.BlbHCastWithMana(t, g, "Flavor Disaster", flavorDisasterType, oracleFlavorDisaster, "{4}{G}", 4, 3, "G", "C", "C", "C", "C")
	if err != nil {
		t.Fatalf("cast Flavor Disaster: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTargetIfOpen(t, g, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if n := flavorDisasterCounters(t, g, id); n != 0 {
		t.Fatalf("cast face up it has %d -1/-1 counters", n)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, id, "reach") {
		t.Fatal("Flavor Disaster lacks reach")
	}
	if p, tg := effectstest.MkmB1PT(t, g, bear); p != 6 || tg != 6 {
		t.Fatalf("the target is %d/%d, want 6/6 (+4/+4)", p, tg)
	}
}

// TestFlavorDisasterTurnedUpByAnEffectGetsNoCounter — the counter rides
// the negamorph cost: an effect that turns it face up pays nothing and
// puts none on, and the trigger then pumps by 4.
func TestFlavorDisasterTurnedUpByAnEffectGetsNoCounter(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.SeedBear(g, me.ID)
	id := effectstest.S36CastFaceDown(t, g, "Flavor Disaster", flavorDisasterType, oracleFlavorDisaster, "negamorph", 4, 3)
	var ok bool
	g.WithWriteLock(func() { ok = g.TurnFaceUpForEffect(uuid.Nil, me.ID, id) })
	if !ok {
		t.Fatal("the effect did not turn it face up")
	}
	if n := flavorDisasterCounters(t, g, id); n != 0 {
		t.Fatalf("turned up by an effect it has %d -1/-1 counters", n)
	}
	effectstest.AnswerPickTargetIfOpen(t, g, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if p, tg := effectstest.MkmB1PT(t, g, bear); p != 6 || tg != 6 {
		t.Fatalf("the target is %d/%d, want 6/6 (+4/+4)", p, tg)
	}
}

// TestFlavorDisasterNegamorphCostMustBePaid — a pool without {G} can't
// turn it face up.
func TestFlavorDisasterNegamorphCostMustBePaid(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	id := effectstest.S36CastFaceDown(t, g, "Flavor Disaster", flavorDisasterType, oracleFlavorDisaster, "negamorph", 4, 3)
	g.WithWriteLock(func() { me.ManaPool.AddMana(effectstest.ManaTokens("R", "C")...) })
	if err := g.PerformSpecialAction(me.ID, id, game.SpecialActionTurnFaceUp, game.SpecialActionParams{Strict: true}); err == nil {
		t.Fatal("turned face up without {G}")
	}
	if !effectstest.FindCardAnywhere(t, g, id).FaceDown {
		t.Fatal("it is face up")
	}
}
