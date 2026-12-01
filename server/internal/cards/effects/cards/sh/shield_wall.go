package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Shield Wall — Instant {1}{W} (Legends, S82 OLD batch 872):
//
//	"Creatures you control get +0/+2 until end of turn."
//
// The set affected is the creatures the caster controls as the spell resolves,
// locked then (CR 611.2c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8148eaa4-6fde-41f2-9b87-ccfc4d8e822f",
		Name:         "Shield Wall",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerPump},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.BoostUntilEOT{Match: effects.And(effects.Creature(), effects.YouControl()), Toughness: 2, Label: "Shield Wall — +0/+2"}.Apply(ctx)
		},
	})
}
