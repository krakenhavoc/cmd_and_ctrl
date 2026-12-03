package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Phyrexian Ornithopter — Artifact Creature — Thopter {1}, 0/2 (Unknown Event,
// S82 gap7 f066, #6479):
//
//	"Flying, toxic 1"
//
// Two printed keywords; toxic is read as a total (CR 702.164b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "2950a304-0c2d-4dcd-b8c7-d77a00f9e091",
		Name:            "Phyrexian Ornithopter",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "toxic 1"},
	})
}
