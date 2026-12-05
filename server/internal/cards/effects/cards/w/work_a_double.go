package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Work a Double — Sorcery {2}{R}{R} (Unstable, S82 GAP7 f150, #6479):
//
//	"Assemble two Contraptions. (Put the top card of your Contraption deck
//	 face up onto one of your sprockets. Then repeat this process.)"
//
// Two assembles, each onto a sprocket you choose, the top card first. You
// assemble, not a Rigger, so Steamflogger Boss does not double it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "04bf6999-0d88-4a27-ad69-f3c4e08adc09",
		Name:         "Work a Double",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.Assemble{N: 2}.Apply(ctx)
		},
	})
}
