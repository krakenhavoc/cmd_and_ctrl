package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Gluttonous Zombie — Creature — Zombie {4}{B} 3/3 (Eighth Edition, #5607):
//
//	"Fear (This creature can't be blocked except by artifact creatures and/or
//	 black creatures.)"
//
// Fear is an engine keyword carried as printed data (CR 702.36b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "6d329bd2-8825-4de9-b3de-749625085015",
		Name:            "Gluttonous Zombie",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"fear"},
	})
}
