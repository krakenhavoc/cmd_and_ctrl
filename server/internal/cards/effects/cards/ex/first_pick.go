package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// First Pick — Instant {3}{G} (Unstable, S82 GAP7 f146, #6479):
//
//	"Destroy target artifact or enchantment. Assemble a Contraption. (Put
//	 the top card of your Contraption deck face up onto one of your
//	 sprockets.)"
//
// The assemble is not conditional on the destruction. A spell whose only
// target became illegal does not resolve at all (CR 608.2b), so it then
// assembles nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5a4859f5-f8ae-4a6b-95a8-94d00f6249de",
		Name:         "First Pick",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets:      effects.BattlefieldSpec("permanent", "target artifact or enchantment", effects.Or(effects.Artifact(), effects.Enchantment())),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if err := effects.DestroyFirstLegalCardTarget(ctx.Game, item); err != nil {
				return err
			}
			return effects.Assemble{N: 1}.Apply(ctx)
		},
	})
}
