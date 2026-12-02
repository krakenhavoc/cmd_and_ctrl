package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Spitting Gourna — Creature — Beast {3}{G}{G}, 3/4 (Onslaught, S82, #5610):
//
//	"Reach
//	 Morph {4}{G}"
//
// Reach is printed data; the face-down cast and the turn-up are the keyword's.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "413e8f01-4ee0-48df-8647-c614db38681e",
		Name:             "Spitting Gourna",
		Completeness:     effects.CompletenessFull,
		PrintedKeywords:  []string{"reach"},
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{4}{G}")},
	})
}
