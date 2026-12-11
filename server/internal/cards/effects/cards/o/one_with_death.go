package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// One with Death — Instant {B} (Mystery Booster 2 playtest, #6479):
//
//	"You lose the game."
//
// LoseTheGame for the caster (CR 104.3e); its error stops the resolution.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f60d0b8c-3086-425f-a53a-769c5badab45",
		Name:         "One with Death",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.LoseTheGame{Player: item.Controller}.Apply(ctx)
		},
	})
}
