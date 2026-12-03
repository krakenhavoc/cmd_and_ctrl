package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Imaginary Friends — Sorcery — Arcane {1}{W} (Mystery Booster 2 playtest, S82
// gap7 f039, #6479):
//
//	"Create three 0/0 white Spirit creature tokens with flying."
//
// Three 0/0 tokens. They are created, and the state-based action that puts a
// 0-toughness creature into its owner's graveyard (CR 704.5f) then removes
// them, as printed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c84119d0-d5a1-4f67-ab16-31d020614c15",
		Name:         "Imaginary Friends",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 3},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.CreateToken{Template: effects.TokenCard("0/0 white Spirit with flying"), N: 3}.Apply(ctx)
		},
	})
}
