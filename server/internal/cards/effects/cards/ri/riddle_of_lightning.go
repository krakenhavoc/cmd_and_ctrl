package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Riddle of Lightning — Instant {3}{R}{R} (Jumpstart, S82 older-set gap c007, #5510):
//
//	"Choose any target. Scry 3, then reveal the top card of your library.
//	 Riddle of Lightning deals damage equal to that card's mana value to that
//	 permanent or player."
//
// A two-step resolution: the scry (which asks the caster to order and sort the
// cards) finishes before the top card is revealed, so the card read is the one
// the scry left on top, and its mana value is read before anything moves (Dark
// Confidant's flip, CR 202.3e). The damage goes to the chosen target if it is
// still legal; an empty library reveals nothing and deals none.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ea480035-9f1b-40c9-a3a5-ce7cd093dfcf",
		Name:         "Riddle of Lightning",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Scry: 3, Answers: game.AnswerRemove},
		Targets:      effects.TargetAny(),
		OnResolve: effects.ResolveSteps(
			effects.Scry{N: 3},
			effects.Instruction(func(ctx *effects.Context) error {
				return effects.SourceDealsComputedDamageToEachLegalTarget(func(ctx *effects.Context) int {
					_, mv, _ := effects.RevealTopReadingManaValue(ctx, "Riddle of Lightning — reveal the top card of your library")
					return mv
				})(ctx.Game, ctx.Item)
			}),
		),
	})
}
