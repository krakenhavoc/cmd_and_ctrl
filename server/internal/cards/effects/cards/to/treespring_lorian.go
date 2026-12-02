package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Treespring Lorian — Creature — Beast {5}{G}, 5/4 (Onslaught, #5610):
//
//	"Morph {5}{G} (You may cast this card face down as a 2/2 creature for
//	 {3}. Turn it face up any time for its morph cost.)"
//
// Towering Baloth's shape: a vanilla morph, turned face up for {5}{G}.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "6f3ed8a1-ff5f-411b-9d87-0cce52f42344",
		Name:             "Treespring Lorian",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{5}{G}")},
	})
}
