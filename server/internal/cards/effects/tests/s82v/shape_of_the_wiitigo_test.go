package testss82v

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S82 seam since-last-upkeep-history (#5458) — Shape of the Wiitigo: "At
// the beginning of your upkeep, put a +1/+1 counter on enchanted creature
// if it attacked or blocked since your last upkeep. Otherwise, remove a
// +1/+1 counter from it." (CR 508.3a, CR 509.3a, CR 400.7.)

const shapeOfTheWiitigoOracle = "16950554-0e39-4705-aab4-7a8734771844"

func TestShapeOfTheWiitigoIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(shapeOfTheWiitigoOracle)
	if !ok {
		t.Fatal("Shape of the Wiitigo is not registered")
	}
	if spec.Name != "Shape of the Wiitigo" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("name %q, completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
}

func shapeOfTheWiitigoCounters(t *testing.T, g *game.Game, id uuid.UUID) int {
	t.Helper()
	return effectstest.LayeredCard(t, g, id).Counters[game.CounterPlusOne]
}

// shapeOfTheWiitigoOn casts the Aura on `host` and resolves it and its
// enters trigger.
func shapeOfTheWiitigoOn(t *testing.T, g *game.Game, host uuid.UUID) {
	t.Helper()
	effectstest.CastCatalogSpell(t, g, "Shape of the Wiitigo", "Enchantment — Aura", shapeOfTheWiitigoOracle, effectstest.CardTarget(host))
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
}

func shapeOfTheWiitigoUnsick(g *game.Game, id uuid.UUID) {
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardByID(g, id).SummonedThisTurn = false })
}

// Six counters on entry; an attack on your own turn, after your upkeep,
// grows it at the next one; an idle round shrinks it; a block on an
// opponent's turn grows it again.
func TestShapeOfTheWiitigoGrowsAfterAnAttackOrABlockAndShrinksOtherwise(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bear := effectstest.B16Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2, "G")
	shapeOfTheWiitigoUnsick(g, bear)
	shapeOfTheWiitigoOn(t, g, bear)
	if got := shapeOfTheWiitigoCounters(t, g, bear); got != 6 {
		t.Fatalf("entered: %d +1/+1 counters, want 6", got)
	}

	// The bear attacks this turn.
	effectstest.DeclareAttack(t, g, opp.ID, bear)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if got := shapeOfTheWiitigoCounters(t, g, bear); got != 7 {
		t.Fatalf("after attacking: %d counters, want 7", got)
	}

	// An idle round: one comes off.
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if got := shapeOfTheWiitigoCounters(t, g, bear); got != 6 {
		t.Fatalf("after an idle round: %d counters, want 6", got)
	}

	// The bear blocks on the opponent's turn: "since your last upkeep"
	// spans the other players' turns.
	attacker := effectstest.B16Creature(g, opp.ID, "Attacker", "Creature — Bear", 1, 1, "G")
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	shapeOfTheWiitigoUnsick(g, attacker)
	effectstest.AdvanceToMain(t, g)
	effectstest.DeclareAttack(t, g, me.ID, attacker)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(bear, attacker); err != nil {
		t.Fatalf("DeclareBlocker: %v", err)
	}
	effectstest.LockInBlocks(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if got := shapeOfTheWiitigoCounters(t, g, bear); got != 7 {
		t.Fatalf("after blocking: %d counters, want 7", got)
	}
}

// Being blocked is not blocking, and an attack before the last upkeep is
// not "since" it: a creature that last attacked two upkeeps ago shrinks.
func TestShapeOfTheWiitigoCountsOnlySinceTheLastUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bear := effectstest.B16Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2, "G")
	shapeOfTheWiitigoUnsick(g, bear)
	shapeOfTheWiitigoOn(t, g, bear)
	effectstest.DeclareAttack(t, g, opp.ID, bear)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if got := shapeOfTheWiitigoCounters(t, g, bear); got != 6 {
		t.Fatalf("an attack two upkeeps ago counted: %d counters, want 6", got)
	}
}

// The history is the creature's own, not the Aura's: the read helper
// reports a declared attack, and nothing for a creature that never fought
// or for one that has since re-entered (CR 400.7).
func TestAttackedOrBlockedSinceYourLastUpkeepReadsTheLog(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bear := effectstest.B16Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2, "G")
	idle := effectstest.B16Creature(g, me.ID, "Idle", "Creature — Bear", 2, 2, "G")
	shapeOfTheWiitigoUnsick(g, bear)
	effectstest.AdvanceToMain(t, g)
	effectstest.DeclareAttack(t, g, opp.ID, bear)
	var attacked, idled, renewed bool
	g.ReadSnapshot(func() {
		attacked = effects.AttackedOrBlockedSinceYourLastUpkeep(g, bear, me.ID)
		idled = effects.AttackedOrBlockedSinceYourLastUpkeep(g, idle, me.ID)
	})
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventETB, CardID: bear, Actor: me.ID})
		renewed = effects.AttackedOrBlockedSinceYourLastUpkeep(g, bear, me.ID)
	})
	if !attacked {
		t.Error("a declared attacker is not seen")
	}
	if idled {
		t.Error("a creature that never fought is seen")
	}
	if renewed {
		t.Error("an attack before the creature's latest entry is seen")
	}
}
