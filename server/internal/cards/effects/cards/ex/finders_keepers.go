package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Finders, Keepers — Sorcery {5}{B} (Unstable, S82 GAP7 f146, #6479):
//
//	"Destroy target creature, then assemble a Contraption. (Put the top
//	 card of your Contraption deck face up onto one of your sprockets.)"
//
// The assemble is not conditional on the destruction.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b78c9f83-5f13-473f-9639-ddb4fd8fe926",
		Name:         "Finders, Keepers",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets:      effects.TargetCreature("target creature"),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if err := effects.DestroyFirstLegalCardTarget(ctx.Game, item); err != nil {
				return err
			}
			return effects.Assemble{N: 1}.Apply(ctx)
		},
	})
}
