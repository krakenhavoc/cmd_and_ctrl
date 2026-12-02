package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sootfeather Flock — Creature — Bird {4}{B}, 3/2 (Legions, S82 OLD gap batch
// d036, #5609):
//
//	"Flying
//	 Morph {3}{B} (You may cast this card face down as a 2/2 creature for {3}.
//	 Turn it face up any time for its morph cost.)"
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "54a4bde3-c61f-44ea-bd2f-cdbf6a76eefa",
		Name:             "Sootfeather Flock",
		Completeness:     effects.CompletenessFull,
		PrintedKeywords:  []string{"flying"},
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{3}{B}")},
	})
}
