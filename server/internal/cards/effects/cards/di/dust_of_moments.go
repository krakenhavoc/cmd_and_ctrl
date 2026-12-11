package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Dust of Moments — Instant {2}{W} (Future Sight, S82, #5594):
//
//	"Choose one —
//	 • Remove two time counters from each permanent and each suspended card.
//	 • Put two time counters on each permanent with a time counter on it and
//	 each suspended card."
//
// Two untargeted bullets over the objects listed as the instruction begins
// (OldD086TimeCounterObjects). Removal takes up to two from each (CR 122.1),
// so a suspended card that loses its last counter is offered its free cast
// (CR 702.62a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "41ccd197-aaec-45cb-9e8f-919c0fb54bb0",
		Name:         "Dust of Moments",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		Modes: effects.ChooseOne(
			effects.ModeDoing("Remove two time counters from each permanent and each suspended card.", nil,
				func(_ *game.StackItem, ctx *effects.Context, _ int) error {
					return effects.OldD086EachTimeCounters(ctx, true)
				}),
			effects.ModeDoing("Put two time counters on each permanent with a time counter on it and each suspended card.", nil,
				func(_ *game.StackItem, ctx *effects.Context, _ int) error {
					return effects.OldD086EachTimeCounters(ctx, false)
				}),
		),
	})
}
