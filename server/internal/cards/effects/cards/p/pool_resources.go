package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Pool Resources — Instant {2}{U} (Alchemy: Bloomburrow, S82 GAP7 batch
// f105, #6479):
//
//	"Gift a tapped Fish
//	 Draw two cards. If the gift was promised, seek two nonland cards
//	 instead."
//
// Gift (CR 702.174, gift.go) gives the chosen opponent a tapped Fish before
// anything else. Then the spell draws two cards, or, when the gift was
// promised, seeks two nonland cards in their place (seek.go, seam S7-03):
// no draw happens in that case.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2069145f-d8af-4386-a874-52a2efb8c7a9",
		Name:         "Pool Resources",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 2, Answers: game.AnswerValue},
		Gift:         effects.GiftATappedFish(),
		OnResolve: effects.ResolveSteps(
			effects.Instruction(func(ctx *effects.Context) error {
				if ctx.GiftPromised() {
					return effects.Seek{N: 2, Match: effects.SeekNonland}.Apply(ctx)
				}
				return effects.DrawCards{N: 2}.Apply(ctx)
			}),
		),
	})
}
