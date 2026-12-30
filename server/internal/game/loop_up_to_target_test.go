package game

import (
	"testing"
)

// loop_up_to_target_test.go — #10213: the cycle detector (ADR 0253) and a
// target picked for an "up to" clause. Flow Engine's trigger targets a
// player and does what it always did; the only difference between the two
// tests is the clause's minimum. A required target keeps the loop
// mandatory, so the ping-pong is still CR 104.4b's draw. "Up to one
// target player" may be answered with no target, which stops the loop:
// the loop holds an optional action and is no draw (Apex Altisaur's
// enrage, seed 11114015).

// seedTargetedPingPong is seedPingPong with Flow's trigger targeting a
// player, `min` to one of them.
func seedTargetedPingPong(t *testing.T, g *Game, min int) {
	t.Helper()
	flow := drawLifeTrigger(drawLabelFlow, drawYouLose, drawGainOne)
	flow.Targets = &TargetSpec{Mode: "player", Label: "up to one target player", Players: true, Min: min, Max: 1}
	seedLifeLoop(t, g, drawLifeTrigger(drawLabelEbb, drawYouGain, drawLoseOne), flow)
}

// targetedPassUntil is drawPassUntil that answers Flow's target prompt
// with the first opponent, the way a player keeping the loop going would.
func targetedPassUntil(t *testing.T, g *Game, limit int, done func() bool) {
	t.Helper()
	opp := g.Seats[1].ID
	for i := 0; i < limit; i++ {
		if done() || g.State != StateActive {
			return
		}
		var pick *PendingChoice
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == PendingChoicePickTarget {
				pick = c
				break
			}
		}
		if pick != nil {
			if err := g.ResolvePickTarget(pick.ID, pick.Chooser, TargetRef{Kind: TargetPlayer, ID: opp}); err != nil {
				t.Fatalf("pick after %d steps: %v", i, err)
			}
			continue
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority after %d steps: %v", i, err)
		}
	}
}

// TestARequiredTargetInALoopIsStillMandatory: "target player" keeps the
// ping-pong mandatory, and it is drawn (ADR 0253's Sanguine Bond case).
func TestARequiredTargetInALoopIsStillMandatory(t *testing.T) {
	g := newActiveGame(t)
	seedTargetedPingPong(t, g, 1)
	targetedPassUntil(t, g, 400, func() bool { return g.LoopCycle != nil })
	if c := g.CurrentLoopCycle(); c == nil || c.Kind != LoopCycleMandatory || c.Outcome != LoopCycleDraw {
		t.Fatalf("cycle %+v, want a mandatory draw announced", c)
	}
	targetedPassUntil(t, g, 100, func() bool { return false })
	if o := g.Result(); o == nil || o.Kind != OutcomeDraw || o.Cause != OutcomeCauseMandatoryLoop {
		t.Fatalf("outcome %+v, want a mandatory-loop draw", o)
	}
}

// TestAnUpToTargetInALoopIsAChoice: "up to one target player" can be
// answered with none, so the same loop is optional (CR 104.4b): never a
// draw, never announced as mandatory.
func TestAnUpToTargetInALoopIsAChoice(t *testing.T) {
	g := newActiveGame(t)
	seedTargetedPingPong(t, g, 0)
	saw := false
	targetedPassUntil(t, g, 600, func() bool {
		if c := g.LoopCycle; c != nil {
			saw = true
			if c.Kind != LoopCycleOptional || c.Outcome == LoopCycleDraw || c.Outcome == LoopCycleRuns {
				t.Fatalf("cycle %+v, want an optional loop", c)
			}
		}
		if n := g.LoopNotice; n != nil && n.Mandatory {
			t.Fatalf("notice %+v is marked mandatory", n)
		}
		return false
	})
	if g.State != StateActive {
		t.Fatalf("the game ended: %+v", g.Result())
	}
	if !saw {
		t.Error("the detector never saw the loop; it should name it optional")
	}
}
