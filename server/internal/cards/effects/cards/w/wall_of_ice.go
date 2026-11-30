package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Wall of Ice — Creature — Wall {2}{G}, 0/7 (Limited Edition Alpha, S82 OLD batch 901, #5642):
//
//	"Defender"
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "1945e165-7636-4727-89ba-3811251ef175",
		Name:            "Wall of Ice",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"defender"},
	})
}
