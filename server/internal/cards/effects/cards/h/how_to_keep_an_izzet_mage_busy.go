package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// How to Keep an Izzet Mage Busy — Sorcery {U/R} (Mystery Booster 2 playtest,
// S82 gap7 f039, #6479):
//
//	"Return How to Keep an Izzet Mage Busy to its owner's hand."
//
// The resolving spell is marked to go to its owner's hand instead of the
// graveyard (game.MarkResolvingSpellReturnsToHandForEffect, Pulse of the
// Forge's exit), so it can be cast again for {U/R}.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c73df59d-60e5-4541-81d9-5481cf2343bd",
		Name:         "How to Keep an Izzet Mage Busy",
		Completeness: effects.CompletenessFull,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			effects.OldD066ReturnSpellToHand(ctx.Game, ctx.Source())
			return nil
		},
	})
}
