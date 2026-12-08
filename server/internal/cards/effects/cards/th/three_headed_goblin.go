package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Three-Headed Goblin — Creature — Goblin Mutant {3}{R}{R}, 3/3 (Unfinity
// The List, GAP8 seam S8-17, #6479):
//
//	"Triple strike (This creature deals first-strike, regular, and
//	 last-strike combat damage.)"
//
// Triple strike puts this creature in all three combat damage steps
// (S8-17, game/last_strike.go): the first-strike step, the regular step
// (as double strike does) and the last-strike step after it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "0c7d18bc-7527-472e-bf0f-6b06ff1c541a",
		Name:            "Three-Headed Goblin",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"triple strike"},
	})
}
