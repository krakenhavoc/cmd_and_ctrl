package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Needleshot Gourna — Creature — Beast {4}{G}{G}, 3/6 (Legions, S82 OLD gap batch
// d035, #5609):
//
//	"Reach (This creature can block creatures with flying.)"
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "8a04fd45-6526-4c73-8b38-5e40a2380451",
		Name:            "Needleshot Gourna",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"reach"},
	})
}
