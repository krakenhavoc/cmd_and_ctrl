package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Discover the Formula — Instant {4}{U}{U} (Alchemy: Innistrad, S82 GAP8
// g005, #6479):
//
//	"Seek three nonland cards, then nonland cards in your hand perpetually
//	 gain "This spell costs {1} less to cast.""
//
// Seek is S7-03's; the cards it finds are in the hand when the second
// instruction runs, so they gain the reduction too. The reduction is S7-04's
// perpetual cost change.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4025bdca-9985-4b3b-a440-993d474310e3",
		Name:         "Discover the Formula",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		OnResolve: effects.ResolveSteps(
			effects.Seek{N: 3, Match: effects.SeekNonland},
			effects.Instruction(func(ctx *effects.Context) error {
				return effects.Gap8HandCardsPerpetuallyCostLess(ctx, ctx.Controller(), func(c game.Card) bool { return !c.IsLand() }, 1)
			}),
		),
	})
}
