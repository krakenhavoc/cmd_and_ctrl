package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Foothill Guide — Creature — Human Cleric {W}, 1/1 (Onslaught):
//
//	"Protection from Goblins
//	 Morph {W}"
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "d91c7e21-43af-40f9-b544-f39d1e77dee9",
		Name:             "Foothill Guide",
		Completeness:     effects.CompletenessFull,
		PrintedKeywords:  []string{"protection from Goblins"},
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{W}")},
	})
}
