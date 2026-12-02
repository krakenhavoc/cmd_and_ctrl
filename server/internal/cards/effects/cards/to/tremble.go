package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tremble — Sorcery {1}{R} (Odyssey, #5613):
//
//	"Each player sacrifices a land of their choice."
//
// Innocent Blood's edict over lands: every player, the caster included, picks one
// of their own in APNAP order; a player with none sacrifices nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0fa0f562-e66f-4630-890a-9a4ae24fd6c0",
		Name:         "Tremble",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.EachPlayerSacrifices{Match: effects.Land(), Label: "a land"}.Apply(ctx)
		},
	})
}
