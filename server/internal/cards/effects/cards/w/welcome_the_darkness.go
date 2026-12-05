package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Welcome the Darkness — Instant {X}{B} (Alchemy: Duskmourn, S82 GAP7 f094,
// #6479):
//
//	"X can't be 0.
//	 Draw X cards. Create an X/X black Demon creature token with flying.
//	 Your life total becomes X. You can't gain life for the rest of the
//	 game."
//
// XFloor makes the announce refuse X = 0 (CR 107.3a, 601.2b). The life total
// becomes X through the life-change path (CR 119.5), so a life total above X
// is a loss and one below is a gain, and only then does the can't-gain-life
// lock begin (CR 119.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c332e88d-5c18-4603-980b-d9b9649dec1c",
		Name:         "Welcome the Darkness",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		XFloor:       1,
		Purpose:      game.Purpose{Draws: 1, Answers: game.AnswerMakesBlocker},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.OldF094WelcomeTheDarkness(ctx, ctx.X())
		},
	})
}
