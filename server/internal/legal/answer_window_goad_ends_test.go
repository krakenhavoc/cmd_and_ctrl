package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// answer_window_goad_ends_test.go — pass10's cause (#7228): goad schedules
// a legacy "goad — the goad ends" delayed trigger for the goader's next
// upkeep (effects.GoadAndScheduleClear). It ends nothing in this binary:
// the goad has already expired as the goader's turn began
// (game.ExpireGoadsForEffect, #1598). A delayed trigger carries its
// payload cards as Targets (DelayedTrigger.stackItem), so the goaded
// player read it as an opponent's item aimed at their creatures and was
// stopped at the goader's upkeep for every sac outlet and pump. The
// payload isn't a target either (CR 115.1). Such a trigger now matches
// nothing; a delayed trigger with another body keeps its match.

// pushDelayedAW puts an opponent's delayed trigger with body `body` on the
// stack, its payload `cards` riding as TargetCard refs as
// DelayedTrigger.stackItem stamps them.
func pushDelayedAW(g *game.Game, by *game.Player, label, body string, cards ...uuid.UUID) {
	var targets []game.TargetRef
	for _, id := range cards {
		targets = append(targets, game.TargetRef{Kind: game.TargetCard, ID: id})
	}
	id := pushAbilityAW(g, by, uuid.Nil, game.StackItemTriggered, label, nil, targets...)
	g.WithWriteLock(func() { g.StackMeta[id].Body = body })
}

func TestAnswersNowGoadEndsTriggerMatchesNothing(t *testing.T) {
	for _, tc := range []struct {
		name string
		body string
		want game.Answers
	}{
		// At an opponent's upkeep with nothing on the stack, restrict is
		// the only match (TestAnswersNowKinds' "an opponent's upkeep").
		{"an opponent's goad-ends trigger listing your creature", game.GoadEndsBody, game.AnswerRestrict},
		{"an opponent's other delayed trigger listing your creature", "test/other-delayed", game.AnswerRestrict | saving},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := newKindBoard(t, 3, false)
			advanceTo(t, b.g, game.StepUpkeep)
			goader := b.g.Seats[b.g.Turn.ActiveSeat]
			pushDelayedAW(b.g, goader, "goad — the goad ends", tc.body, b.bear)
			givePriority(b.g, b.seat)
			b.check(t, tc.want)
		})
	}
}
