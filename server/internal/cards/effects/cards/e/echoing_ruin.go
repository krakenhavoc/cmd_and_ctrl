package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Echoing Ruin — Sorcery {1}{R} (Darksteel, S82 OLD, #5605):
//
//	"Destroy target artifact and all other artifacts with the same name as that
//	 artifact."
//
// Echoing Calm's shape over artifacts.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e04ca2dc-873e-4d80-b1d7-4873ffdb3af5",
		Name:         "Echoing Ruin",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPermanent("target artifact", effects.Artifact()),
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.EchoingDestroyAllWithTheTargetsName(ctx, effects.Artifact())
		},
	})
}
