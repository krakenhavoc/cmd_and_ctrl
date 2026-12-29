package game

import (
	"testing"

	"github.com/google/uuid"
)

// loop_cycle_test.go — the cycle detector (ADR 0253, #10139) on the
// Ebb and Flow engines of loop_draw_test.go, at the production
// threshold: the detector speaks after three identical iterations, long
// before ADR 0055's breaker would at 25.

// TestTheDetectorDrawsAMandatoryLoopThatChangesNothing: the ping-pong is
// announced after three identical iterations, as a draw if it comes
// round once more (CR 104.4b), and it is a draw one iteration later.
func TestTheDetectorDrawsAMandatoryLoopThatChangesNothing(t *testing.T) {
	g := newActiveGame(t)
	_, flow := seedPingPong(t, g)

	resolutions := 0
	drawPassUntil(t, g, 200, func() bool {
		resolutions = g.TurnTally.Resolved[g.objectTallyKeyLocked(flow, drawLabelFlow)]
		return g.LoopCycle != nil
	})
	c := g.CurrentLoopCycle()
	if c.Kind != LoopCycleMandatory || c.Outcome != LoopCycleDraw || c.Period != 2 || c.Iterations != 3 {
		t.Fatalf("cycle %+v, want a mandatory draw of period 2 after 3 iterations", c)
	}
	if resolutions > 3 {
		t.Errorf("announced after %d Flow resolutions, want 3", resolutions)
	}
	if c.Name != "Ebb Engine ⇄ Flow Engine" && c.Name != "Flow Engine ⇄ Ebb Engine" {
		t.Errorf("name %q", c.Name)
	}
	if !g.MandatoryLoopStanding() || !g.AutoPassSuspended() {
		t.Error("a person's automatic passing must hold before a draw, and a bot must pass (the mandatory notice)")
	}
	if loopShortcutPrompt(g) != nil {
		t.Error("a mandatory loop was offered a shortcut")
	}
	passes := drawPassUntil(t, g, 50, func() bool { return false })
	if passes != 2*len(g.Seats) {
		t.Errorf("the draw took %d passes after the announcement, want %d (one iteration)", passes, 2*len(g.Seats))
	}
	o := g.Result()
	if o == nil || o.Kind != OutcomeDraw || o.Cause != OutcomeCauseMandatoryLoop {
		t.Fatalf("outcome %+v, want a mandatory-loop draw", o)
	}
	if g.LoopCycle != nil || g.LoopNotice != nil {
		t.Errorf("cycle %+v, notice %+v outlived the game", g.LoopCycle, g.LoopNotice)
	}
}

// TestADecisionAfterTheAnnouncementIsNotADraw: CR 732.5, anybody may
// break the loop. A decision between the announcement and the next
// iteration breaks the cycle's shape.
func TestADecisionAfterTheAnnouncementIsNotADraw(t *testing.T) {
	g := newActiveGame(t)
	seedPingPong(t, g)
	drawPassUntil(t, g, 200, func() bool { return g.LoopCycle != nil })
	g.WithWriteLock(func() { g.EmitEvent(Event{Kind: EventCast, Actor: g.Seats[1].ID, CardID: uuid.New()}) })
	passAroundOnce(t, g)
	passAroundOnce(t, g)
	if g.State != StateActive {
		t.Fatalf("a decision under the announcement still drew: %+v", g.Outcome)
	}
}

// TestALoopThatEndsTheGameRuns: Flow drains every opponent. Mandatory,
// but every iteration takes an opponent who can lose closer to 0, so it
// is no draw: it runs, the breaker stays out of it, and it ends with
// its controller winning (CR 104.2a).
func TestALoopThatEndsTheGameRuns(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	seedLifeLoop(t, g,
		drawLifeTrigger(drawLabelEbb, drawYouGain, drawDrainOpponents),
		drawLifeTrigger(drawLabelFlow, drawOpponentLoses, drawGainOne))
	sawRun := false
	drawPassUntil(t, g, 2000, func() bool {
		if g.LoopCycle != nil {
			if g.LoopCycle.Outcome != LoopCycleRuns {
				t.Fatalf("cycle %+v, want it running", g.LoopCycle)
			}
			sawRun = true
			if !g.LoopCycleRunning() || g.AutoPassSuspended() {
				t.Fatal("a running loop must not suspend automatic passing")
			}
		}
		return false
	})
	if !sawRun {
		t.Error("the detector never saw the draining loop")
	}
	if o := g.Result(); o == nil || o.Kind != OutcomeWin || o.Winner != me.ID {
		t.Fatalf("outcome %+v, want %s to win", o, me.Name)
	}
}

// TestALifeLoopIntoAPlayerWhoCantLoseIsADraw: the same drain, with the
// opponent unable to lose by life. Its life only falls, for ever: no way
// to stop, so a draw.
func TestALifeLoopIntoAPlayerWhoCantLoseIsADraw(t *testing.T) {
	g := newActiveGame(t)
	withCatalogGameEndGates(t)
	for _, p := range g.Seats[1:] {
		seedGatePermanent(g, p, testAngelOracle, "Platinum Angel")
	}
	seedLifeLoop(t, g,
		drawLifeTrigger(drawLabelEbb, drawYouGain, drawDrainOpponents),
		drawLifeTrigger(drawLabelFlow, drawOpponentLoses, drawGainOne))
	drawPassUntil(t, g, 400, func() bool { return g.LoopCycle != nil })
	if c := g.CurrentLoopCycle(); c.Outcome != LoopCycleDraw {
		t.Fatalf("cycle %+v, want a draw announced", c)
	}
	drawPassUntil(t, g, 50, func() bool { return false })
	if o := g.Result(); o == nil || o.Kind != OutcomeDraw || o.Cause != OutcomeCauseMandatoryLoop {
		t.Fatalf("outcome %+v, want a mandatory-loop draw", o)
	}
}

// TestAnOptionalLoopOpensTheShortcut: Flow's gain is a "you may". After
// three identical iterations, each answered yes, the detector names the
// loop optional and arms ADR 0193's recording for the player making the
// choice; nothing is a draw.
func TestAnOptionalLoopOpensTheShortcut(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	flow := drawLifeTrigger(drawLabelFlow, drawYouLose, drawGainOne)
	flow.OptionalPrompt = &TriggerOptionalPrompt{Question: "Gain 1 life?"}
	seedLifeLoop(t, g, drawLifeTrigger(drawLabelEbb, drawYouGain, drawLoseOne), flow)

	answered := 0
	for i := 0; i < 400 && g.LoopCycle == nil; i++ {
		if c := drawFirstChoiceOfKind(g, PendingChoiceTriggerPrompt); c != nil {
			if err := g.ResolveTriggerPrompt(c.ID, c.Chooser, true); err != nil {
				t.Fatalf("ResolveTriggerPrompt: %v", err)
			}
			answered++
			continue
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	c := g.CurrentLoopCycle()
	if c == nil || c.Kind != LoopCycleOptional || c.Outcome != LoopCycleProposal || c.Controller != me.ID {
		t.Fatalf("cycle %+v after %d answers, want an optional loop proposed for %s", c, answered, me.Name)
	}
	if answered > 4 {
		t.Errorf("found after %d answers, want about 3", answered)
	}
	r := g.CurrentLoopRecording()
	if r == nil || !r.Auto || r.Recorder != me.ID {
		t.Fatalf("recording %+v, want an automatic one for %s", r, me.Name)
	}
	if g.LoopNotice != nil || g.State != StateActive {
		t.Errorf("notice %+v, state %s", g.LoopNotice, g.State)
	}
}

// TestABotsOptionalLoopIsOnlyNoted: a bot never records or proposes a
// loop (ADR 0193 owner decision 9).
func TestABotsOptionalLoopIsOnlyNoted(t *testing.T) {
	g := newActiveGame(t)
	g.Seats[0].IsBot = true
	flow := drawLifeTrigger(drawLabelFlow, drawYouLose, drawGainOne)
	flow.OptionalPrompt = &TriggerOptionalPrompt{Question: "Gain 1 life?"}
	seedLifeLoop(t, g, drawLifeTrigger(drawLabelEbb, drawYouGain, drawLoseOne), flow)
	for i := 0; i < 400 && g.LoopCycle == nil; i++ {
		if c := drawFirstChoiceOfKind(g, PendingChoiceTriggerPrompt); c != nil {
			if err := g.ResolveTriggerPrompt(c.ID, c.Chooser, true); err != nil {
				t.Fatalf("ResolveTriggerPrompt: %v", err)
			}
			continue
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	if c := g.CurrentLoopCycle(); c == nil || c.Outcome != LoopCycleNoted {
		t.Fatalf("cycle %+v, want noted", c)
	}
	if g.LoopRecording != nil {
		t.Errorf("a bot was given a recording: %+v", g.LoopRecording)
	}
}

// TestALoopThatPilesUpCountersIsLeftToTheBreaker: a counter each time
// round may be heading for a threshold the detector cannot see, so it
// is not called a draw; ADR 0055's notice and shortcut keep it.
func TestALoopThatPilesUpCountersIsLeftToTheBreaker(t *testing.T) {
	g := newActiveGame(t)
	g.LoopThreshold = 8
	seedLifeLoop(t, g,
		drawLifeTrigger(drawLabelEbb, drawYouGain, drawLoseOne),
		drawLifeTrigger(drawLabelFlow, drawYouLose, func(g *Game, source, controller uuid.UUID) error {
			if c := g.findCardByIDLocked(source); c != nil {
				if c.Counters == nil {
					c.Counters = map[string]int{}
				}
				c.Counters["charge"]++
			}
			return drawGainOne(g, source, controller)
		}))
	drawPassUntil(t, g, 400, func() bool {
		if g.LoopCycle != nil {
			t.Fatalf("the detector claimed a loop that piles up counters: %+v", g.LoopCycle)
		}
		return g.LoopNotice != nil
	})
	if g.State != StateActive || loopShortcutPrompt(g) == nil {
		t.Fatalf("state %s: want the breaker's shortcut prompt", g.State)
	}
}

// TestUndoRewindsTheDetectedLoop: the cycle and its history ride the
// undo clone (ADR 0253, #522).
func TestUndoRewindsTheDetectedLoop(t *testing.T) {
	g := newActiveGame(t)
	seedPingPong(t, g)
	before := g.Clone()
	drawPassUntil(t, g, 200, func() bool { return g.LoopCycle != nil })
	after := g.Clone()
	if after.LoopCycle == nil || len(after.TurnTally.LoopBeats) == 0 {
		t.Fatalf("the clone dropped the cycle: %+v", after.LoopCycle)
	}
	after.LoopCycle.Iterations = 99
	if g.LoopCycle.Iterations == 99 {
		t.Error("the clone shares the live cycle")
	}
	g.RestoreFrom(before)
	if g.LoopCycle != nil {
		t.Errorf("restore kept the cycle: %+v", g.LoopCycle)
	}
}

// TestARepeatedChoiceThatSpendsCountersIsNoLoop: the optional ping-pong
// with Flow removing a counter from itself each time round, the shape
// of "remove a +1/+1 counter: deal 1 damage" activated again and again
// (four false flags in the first 204-game arena census). It is paid out
// of a stock that runs out, so it is a finite repetition, not a loop
// (CR 732.1b), and nothing is announced.
func TestARepeatedChoiceThatSpendsCountersIsNoLoop(t *testing.T) {
	g := newActiveGame(t)
	flow := drawLifeTrigger(drawLabelFlow, drawYouLose, func(g *Game, source, controller uuid.UUID) error {
		if c := g.findCardByIDLocked(source); c != nil && c.Counters[CounterPlusOne] > 0 {
			c.Counters[CounterPlusOne]--
		}
		return drawGainOne(g, source, controller)
	})
	flow.OptionalPrompt = &TriggerOptionalPrompt{Question: "Gain 1 life?"}
	_, flowID := seedLifeLoop(t, g, drawLifeTrigger(drawLabelEbb, drawYouGain, drawLoseOne), flow)
	g.WithWriteLock(func() {
		if c := g.findCardByIDLocked(flowID); c != nil {
			c.Counters = map[string]int{CounterPlusOne: 50}
		}
	})
	answered := 0
	for i := 0; i < 400 && answered < 12; i++ {
		if g.LoopCycle != nil {
			t.Fatalf("a repetition that spends counters was announced: %+v", g.LoopCycle)
		}
		if c := drawFirstChoiceOfKind(g, PendingChoiceTriggerPrompt); c != nil {
			if err := g.ResolveTriggerPrompt(c.ID, c.Chooser, true); err != nil {
				t.Fatalf("ResolveTriggerPrompt: %v", err)
			}
			answered++
			continue
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	if answered < 12 {
		t.Fatalf("only %d answers", answered)
	}
}
