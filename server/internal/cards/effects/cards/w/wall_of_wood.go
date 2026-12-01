package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Wall of Wood — Creature — Wall {G}, 0/3 (Limited Edition Alpha, S82 OLD batch 901, #5642):
//
//	"Defender"
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "aa5e6894-8c97-46f8-a0fd-07c6db51e9a7",
		Name:            "Wall of Wood",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"defender"},
	})
}
