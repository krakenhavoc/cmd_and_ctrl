package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Pyrotechnics — Sorcery {4}{R} (Fate Reforged, S82 gap batch c012, #5552):
//
//	"Pyrotechnics deals 4 damage divided as you choose among any number of
//	 targets."
//
// Roil's Retribution's division (CR 601.2d, each target at least 1) over any
// target; a target that is illegal on resolution is skipped (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "794b9ddf-1660-441f-9cc2-a0f5d4d0cf22",
		Name:         "Pyrotechnics",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{EmptyWhen: game.EmptyWithoutTargets, Answers: game.AnswerRemove},
		Targets:      effects.TargetAny().WithCount(0, 0).Dividing(effects.Divide(4)),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.DealDividedDamage(ctx)
		},
	})
}
