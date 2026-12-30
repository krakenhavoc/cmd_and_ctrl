package game

import (
	"testing"

	"github.com/google/uuid"
)

// loop_tapped_tokens_test.go — #10214: the cycle detector (ADR 0253) and
// tokens tapped as a cost. The board's shape leaves tokens out, so a
// repeated choice that taps a different untapped token each time round
// (Station's "tap another untapped creature you control", seed 11113018)
// looked like three identical iterations. Untapped tokens are a stock it
// draws down, like counters or mana: a finite repetition, not a loop (CR
// 732.1b). A loop that makes a fresh untapped token each time round
// (Kiki-Jiki's shape) is still a loop.

const loopTokenType = "Token Creature — Soldier"

func pushLoopToken(g *Game, controller uuid.UUID) {
	g.Battlefield.PushTop(Card{InstanceID: uuid.New(), Name: "Soldier", TypeLine: loopTokenType, Owner: controller, Controller: controller})
}

// optionalFlowLoop runs the Ebb/Flow ping-pong with Flow's gain a "you
// may", doing `each` every time it resolves, and answers yes until
// `answers` iterations have gone round. It returns whether the detector
// raised a cycle.
func optionalFlowLoop(t *testing.T, g *Game, answers int, each func(g *Game, controller uuid.UUID)) *LoopCycle {
	t.Helper()
	flow := drawLifeTrigger(drawLabelFlow, drawYouLose, func(g *Game, source, controller uuid.UUID) error {
		each(g, controller)
		return drawGainOne(g, source, controller)
	})
	flow.OptionalPrompt = &TriggerOptionalPrompt{Question: "Gain 1 life?"}
	seedLifeLoop(t, g, drawLifeTrigger(drawLabelEbb, drawYouGain, drawLoseOne), flow)
	answered := 0
	for i := 0; i < 400 && answered < answers && g.LoopCycle == nil; i++ {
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
	return g.CurrentLoopCycle()
}

// TestTappingADifferentTokenEachTimeIsNoLoop: twelve times round, each
// tapping one of twenty untapped tokens, and nothing is announced.
func TestTappingADifferentTokenEachTimeIsNoLoop(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0].ID
	for range 20 {
		pushLoopToken(g, me)
	}
	c := optionalFlowLoop(t, g, 12, func(g *Game, controller uuid.UUID) {
		for i := range g.Battlefield.Cards {
			if c := &g.Battlefield.Cards[i]; c.Controller == controller && !c.Tapped && IsTokenPtr(c) {
				c.Tapped = true
				return
			}
		}
	})
	if c != nil {
		t.Fatalf("a repetition that taps a different token each time was announced: %+v", c)
	}
	tapped := 0
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].Tapped {
			tapped++
		}
	}
	if tapped < 6 {
		t.Fatalf("only %d tokens tapped; the loop did not go round", tapped)
	}
}

// TestALoopThatMakesAnUntappedTokenIsStillSeen: the same loop making a
// fresh untapped token each time round is an optional loop, and the
// shortcut is offered.
func TestALoopThatMakesAnUntappedTokenIsStillSeen(t *testing.T) {
	g := newActiveGame(t)
	c := optionalFlowLoop(t, g, 12, func(g *Game, controller uuid.UUID) { pushLoopToken(g, controller) })
	if c == nil || c.Kind != LoopCycleOptional || c.Outcome != LoopCycleProposal {
		t.Fatalf("cycle %+v, want an optional loop proposed", c)
	}
}
