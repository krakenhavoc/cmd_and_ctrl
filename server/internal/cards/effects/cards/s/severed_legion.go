package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Severed Legion — Creature — Zombie {1}{B}{B} 2/2 (Eighth Edition, #5607):
//
//	"Fear (This creature can't be blocked except by artifact creatures and/or
//	 black creatures.)"
//
// Fear is an engine keyword carried as printed data (CR 702.36b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "34a8a658-a5f6-406f-99d8-c32ea2e26202",
		Name:            "Severed Legion",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"fear"},
	})
}
