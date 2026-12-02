package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Towering Baloth — Creature — Beast {6}{G}{G}, 7/6 (Onslaught, #5610):
//
//	"Morph {6}{G} (You may cast this card face down as a 2/2 creature for
//	 {3}. Turn it face up any time for its morph cost.)"
//
// Battering Craghorn's shape without the keyword: face down a 2/2 for {3},
// turned face up for {6}{G} (CR 702.37).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "3607d700-5a05-4e68-8863-3514c68566ef",
		Name:             "Towering Baloth",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{6}{G}")},
	})
}
