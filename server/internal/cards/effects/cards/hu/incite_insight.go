package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Incite Insight — Sorcery {X}{U}{U} (Unstable, The List, S82 GAP7 f144,
// #6479):
//
//	"Assemble X Contraptions. (To assemble a Contraption, put the top card
//	 of your Contraption deck face up onto one of your sprockets.)"
//
// X times, you choose a sprocket and the top card of your Contraption deck
// enters the battlefield on it (game/contraptions.go). You assemble, not a
// Rigger, so Steamflogger Boss does not double it. X of 0, or no
// Contraption deck, assembles nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3eb5dabf-1c38-4c79-b5df-aa52c97d2c3b",
		Name:         "Incite Insight",
		Completeness: effects.CompletenessFull,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.Assemble{X: true}.Apply(ctx)
		},
	})
}
