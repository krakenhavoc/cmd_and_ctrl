package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Eternal Flame — Sorcery {2}{R}{R} (The Dark, S82 OLD b857, #5638):
//
//	"Eternal Flame deals X damage to target opponent or planeswalker and half X damage, rounded
//	 up, to you, where X is the number of Mountains you control."
//
// X is counted once as it resolves (CR 608.2h) and both halves are one damage event (CR 120.2).
//
// No simplification.
func init() {
	mountains := effects.OldB857SubtypesYouControl("Mountain")
	effects.Register(effects.Spec{
		OracleID:     "b3119f27-45fd-4411-8a09-5f8d3cd8d927",
		Name:         "Eternal Flame",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetOpponentOrPlaneswalker(),
		Purpose:      game.Purpose{Answers: game.AnswerRemove, NeedsLandTypes: "Mountain"},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.OldB857TargetAndYou(mountains, func(c *effects.Context) int { return (mountains(c) + 1) / 2 })(ctx.Game, item)
		},
	})
}
