package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Perilous Iteration — Sorcery {R}{G} (Alchemy: The Brothers' War, S82 GAP7
// batch f106, #6479):
//
//	"Seek a card with mana value 2 or less and a card with mana value 3 or
//	 greater. Discard those cards at the beginning of your next turn's end
//	 step."
//
// Two seeks (seek.go, seam S7-03), each its own random card, so they are two
// different cards; a seek that finds nothing leaves the other as it is.
// The cards that reached the hand are the payload of one delayed trigger
// (CR 603.7) at the beginning of the end step of the caster's next turn,
// which discards those still in the hand (SeekDiscardLater).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3bfb1c8d-ea6f-448a-b8a3-a879a27dfe4d",
		Name:         "Perilous Iteration",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tutors: 2},
		OnResolve: effects.ResolveSteps(effects.SeekDiscardLater{
			YourNextTurn: true,
			Matches: []func(c game.Card) bool{
				func(c game.Card) bool { return c.ManaValue() <= 2 },
				func(c game.Card) bool { return c.ManaValue() >= 3 },
			},
		}),
	})
}
