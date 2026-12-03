package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Steamfloggery — Instant {4}{R}{R} (Unstable, S82 GAP7 f149, #6479):
//
//	"Roll a six-sided die. Assemble a number of Contraptions equal to the
//	 result. (To assemble a Contraption, put the top card of your Contraption
//	 deck face up onto one of your sprockets.)"
//
// The die goes through the one dice door and its tail assembles the
// result's worth (CR 706). You assemble, not a Rigger, so Steamflogger Boss
// does not double it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0c2ba70e-6bc9-4df6-8be1-ea0ebf52289c",
		Name:         "Steamfloggery",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.RollDice{Sides: 6, N: 1, Then: steamfloggeryRolled}.Apply(ctx)
		},
	})
}

// steamfloggeryRolled assembles the result. An on-disk key: never renamed,
// never reused.
var steamfloggeryRolled = effects.DiceTail("dice/steamfloggery-assemble", func(ctx *effects.Context, rolls []int) error {
	return effects.Assemble{N: rolls[0]}.Apply(ctx)
})
