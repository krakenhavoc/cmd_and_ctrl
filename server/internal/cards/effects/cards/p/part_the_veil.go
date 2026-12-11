package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Part the Veil — Instant — Arcane {3}{U} (Champions of Kamigawa, S82 OLD gap
// batch d116, #5603):
//
//	"Return all creatures you control to their owner's hand."
//
// Aethersquall Ancient's mass bounce without the exception: every creature its
// controller controls as it resolves, each to its owner's hand.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c8ca2523-0511-4415-b85e-7834d3cb1d0c",
		Name:         "Part the Veil",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerSurvive},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.BounceAllMatching{Match: effects.And(effects.Creature(), effects.YouControl())}.Apply(ctx)
		},
	})
}
