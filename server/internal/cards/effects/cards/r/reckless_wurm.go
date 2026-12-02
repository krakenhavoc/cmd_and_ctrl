package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Reckless Wurm — Creature — Wurm {3}{R}{R}, 4/4 (Planar Chaos, #5595, S82 gap
// batch d084):
//
//	"Trample
//	 Madness {2}{R} (If you discard this card, discard it into exile. When you do,
//	 cast it for its madness cost or put it into your graveyard.)"
//
// Madness is the engine's keyword (Basking Rootwalla): the cost is the string
// the card declares.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "c9159396-81d3-4f81-88b4-dda163ff4b74",
		Name:            "Reckless Wurm",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample"},
		Madness:         "{2}{R}",
	})
}
