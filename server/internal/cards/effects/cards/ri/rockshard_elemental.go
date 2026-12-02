package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Rockshard Elemental — Creature — Elemental {5}{R}{R}, 4/3 (Legions, S82 OLD gap
// batch d036, #5609):
//
//	"Double strike (This creature deals both first-strike and regular combat damage.)
//	 Morph {4}{R}{R} (You may cast this card face down as a 2/2 creature for {3}.
//	 Turn it face up any time for its morph cost.)"
//
// Face down it is a 2/2 with no abilities (CR 708.2a); turned face up it is the
// same object with double strike (CR 708.8).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "82cfba28-283f-44f6-8478-fd39ea5a1a29",
		Name:             "Rockshard Elemental",
		Completeness:     effects.CompletenessFull,
		PrintedKeywords:  []string{"double strike"},
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{4}{R}{R}")},
	})
}
