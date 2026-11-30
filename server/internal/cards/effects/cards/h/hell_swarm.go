package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Hell Swarm — Instant {B} (Legends, S82 OLD batch 872):
//
//	"All creatures get -1/-0 until end of turn."
//
// The set affected is every creature on the battlefield as the spell resolves,
// locked then (CR 611.2c), whoever controls it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f8df23ed-e239-435a-a4a9-cf10da6df28f",
		Name:         "Hell Swarm",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.BoostUntilEOT{Match: effects.Creature(), Power: -1, Label: "Hell Swarm — -1/-0"}.Apply(ctx)
		},
	})
}
