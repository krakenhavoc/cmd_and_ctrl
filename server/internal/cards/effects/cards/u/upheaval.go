package cardsu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Upheaval — Sorcery {4}{U}{U} (Modern Horizons 2, S82 older-set gap c005, #5501):
//
//	"Return all permanents to their owners' hands."
//
// Every permanent leaves in one simultaneous event (BounceAllMatching), tokens
// ceasing to exist as they go (CR 111.7), exactly as Worldpurge's first half.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7cafc972-a6f5-4cac-a3d3-8a3ae36ffb1e",
		Name:         "Upheaval",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Sweep: game.Sweep{Matches: game.SweepAllPermanents, How: game.SweepBounce}},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.BounceAllMatching{
				Match: func(*game.Game, uuid.UUID, game.Card) bool { return true },
			}.Apply(ctx)
		},
	})
}
