package game

import (
	"testing"

	"github.com/google/uuid"
)

// loop_extra_phases_test.go — #10182: a run of extra combat phases is
// finite, so it is no CR 104.4b loop. Moraug, Fury of Akoum's landfall
// adds a combat phase per land; its "at the beginning of each combat"
// untap trigger resolves the same way in every one of them, and when
// nobody attacks the board comes back the same each time round. Each
// combat uses up one queued phase, so the sequence runs out on its own:
// the detector read it as a mandatory loop and drew the game (strength47,
// deal 790890, turn 12).

const (
	extraCombatsOracle = "test-10182-moraug"
	extraCombatsLabel  = "Test Moraug — untap all creatures you control"
)

// seedExtraCombats puts a "at the beginning of each combat, untap all
// creatures you control" permanent and an untapped creature under the
// active player, walks to the precombat main phase, and queues `extra`
// additional combat phases after it.
func seedExtraCombats(t *testing.T, g *Game, extra int) uuid.UUID {
	t.Helper()
	advanceIntoStep(t, g, StepPrecombatMain)
	active := g.Seats[g.Turn.ActiveSeat]
	moraug := uuid.New()
	g.Battlefield.PushTop(Card{
		InstanceID: moraug, Name: "Test Moraug", OracleID: extraCombatsOracle,
		TypeLine: "Legendary Creature — Minotaur Warrior", Owner: active.ID, Controller: active.ID,
	})
	pushScopedTestCreature(g, active.ID, 2, 2)
	withCatalogTriggers(t, func(id string) []TriggeredAbility {
		if id != extraCombatsOracle {
			return nil
		}
		return []TriggeredAbility{{
			Watches: []EventKind{EventStepBegan},
			AppliesTo: func(ev Event, source *Card, _ Characteristic, g *Game) bool {
				return ev.Step == StepBeginCombat && g.Seats[g.Turn.ActiveSeat].ID == source.Controller
			},
			Build: func(_ Event, source *Card, _ Characteristic, _ *Game) *StackItem {
				return newTriggeredItemForTest(source, extraCombatsLabel, func(g *Game, item *StackItem) error {
					for i := range g.Battlefield.Cards {
						if c := &g.Battlefield.Cards[i]; c.Controller == item.Controller && c.IsCreature() {
							c.Tapped = false
						}
					}
					return nil
				})
			},
		}}
	})
	g.WithWriteLock(func() {
		for i := 0; i < extra; i++ {
			g.AddPhasesForEffect(moraug, PhaseAnchor{Kind: AnchorThisPhase}, PhaseKindCombat)
		}
	})
	return moraug
}

// TestExtraCombatsWithNoAttackIsNoLoop: four extra combats plus the
// turn's own, the untap trigger in each, no attackers declared. The turn
// reaches its second main phase with no loop announced and no draw.
func TestExtraCombatsWithNoAttackIsNoLoop(t *testing.T) {
	g := newActiveGame(t)
	moraug := seedExtraCombats(t, g, 4)
	drawPassUntil(t, g, 400, func() bool {
		if g.LoopCycle != nil {
			t.Fatalf("a finite run of extra combats was read as a loop: %+v", g.LoopCycle)
		}
		return g.Turn.Step == StepPostcombatMain
	})
	if g.State != StateActive {
		t.Fatalf("the game ended: %+v", g.Result())
	}
	for _, ev := range g.Events {
		if ev.Kind == EventLoopRecording {
			t.Errorf("loop line %q (%s)", ev.Label, ev.Call)
		}
	}
	if g.LoopNotice != nil {
		t.Errorf("loop notice %+v", g.LoopNotice)
	}
	if n := g.TurnTally.Resolved[g.objectTallyKeyLocked(moraug, extraCombatsLabel)]; n != 5 {
		t.Errorf("the untap trigger resolved %d times, want 5 (one per combat)", n)
	}
}

// TestAMandatoryLoopWithExtraCombatsQueuedIsStillADraw: the queue only
// tells iterations apart when the loop uses it up. Ebb and Flow trading
// a life inside the precombat main phase, with extra combats still to
// come, leave the queue alone, so the loop is still CR 104.4b's draw.
func TestAMandatoryLoopWithExtraCombatsQueuedIsStillADraw(t *testing.T) {
	g := newActiveGame(t)
	advanceIntoStep(t, g, StepPrecombatMain)
	g.WithWriteLock(func() {
		g.AddPhasesForEffect(uuid.Nil, PhaseAnchor{Kind: AnchorThisPhase}, PhaseKindCombat)
		g.AddPhasesForEffect(uuid.Nil, PhaseAnchor{Kind: AnchorThisPhase}, PhaseKindCombat)
	})
	seedPingPong(t, g)
	drawPassUntil(t, g, 200, func() bool { return g.LoopCycle != nil })
	if c := g.CurrentLoopCycle(); c.Kind != LoopCycleMandatory || c.Outcome != LoopCycleDraw {
		t.Fatalf("cycle %+v, want a mandatory draw", c)
	}
	drawPassUntil(t, g, 50, func() bool { return false })
	if o := g.Result(); o == nil || o.Kind != OutcomeDraw || o.Cause != OutcomeCauseMandatoryLoop {
		t.Fatalf("outcome %+v, want a mandatory-loop draw", o)
	}
}
