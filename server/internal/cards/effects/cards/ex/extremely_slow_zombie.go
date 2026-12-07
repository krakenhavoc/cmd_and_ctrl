package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Extremely Slow Zombie — Creature — Zombie {1}{B}, 3/3 (Unstable, GAP8
// seam S8-17, #6479):
//
//	"Last strike (This creature deals combat damage after creatures
//	 without last strike.)"
//
// Last strike is the engine's last-strike combat damage step (S8-17,
// game/last_strike.go): a combat in which it attacks or blocks gets a
// step after the regular one, and this creature deals its combat damage
// there and not in the regular step.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "058aaeab-289e-43a8-9718-e38089a235d5",
		Name:            "Extremely Slow Zombie",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"last strike"},
	})
}
