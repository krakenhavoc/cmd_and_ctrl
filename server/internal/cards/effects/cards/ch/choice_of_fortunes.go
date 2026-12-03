package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Choice of Fortunes — Sorcery {2}{U} (Alchemy: Streets of New Capenna, S82
// GAP7 batch f111, #6479):
//
//	"Seek two cards. You may shuffle them into your library. If you do,
//	 seek two cards.
//	 You have no maximum hand size for the rest of the game."
//
// The maximum hand size is lifted first (it does not depend on the seek).
// The two sought cards go to the hand; the controller may shuffle those two
// (if still in the hand) into the library, and a yes shuffles the library
// and seeks two more (seek.go, seam S7-03). See effects.S82F111ChoiceOfFortunes.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "467bb850-d9c1-40d7-8a2a-40b62f8fde34",
		Name:         "Choice of Fortunes",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tutors: 4},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.S82F111ChoiceOfFortunes(ctx)
		},
	})
}
