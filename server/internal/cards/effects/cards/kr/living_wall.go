package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Living Wall — Artifact Creature — Wall {4}, 0/6 (Limited Edition Alpha, S82 OLD b899, #5642):
//
//	"Defender
//	 {1}: Regenerate this creature."
//
// Defender is a printed keyword; the regeneration is the shared
// "<cost>: Regenerate this creature" row (CR 701.19).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "4844312c-3c9d-4ca1-986d-4ad35e68454e",
		Name:            "Living Wall",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"defender"},
		Activated:       []effects.ActivatedAbility{effects.RegenerateThisRow("{1}")},
	})
}
