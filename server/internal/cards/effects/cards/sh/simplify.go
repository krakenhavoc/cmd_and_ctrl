package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Simplify — Sorcery {G} (Odyssey, #5613):
//
//	"Each player sacrifices an enchantment of their choice."
//
// Innocent Blood's edict over enchantments: every player, the caster
// included, picks one of their own in APNAP order; a player with none
// sacrifices nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "853cac98-34dc-471f-af87-1a94b0022b67",
		Name:         "Simplify",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.EachPlayerSacrifices{Match: effects.Enchantment(), Label: "an enchantment"}.Apply(ctx)
		},
	})
}
