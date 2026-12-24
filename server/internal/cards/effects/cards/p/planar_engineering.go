package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Planar Engineering — Sorcery {3}{G} (EDHREC rank 3542):
//
//	"Sacrifice two lands. Search your library for four basic land
//	 cards, put them onto the battlefield tapped, then shuffle."
//
// Two lands into four tapped basics, and a landfall deck's best
// friend. The sacrifice is the caster's own choice — two sacrifice
// prompts over their lands, one land each (the b17PlayerSacrificesN
// shape); a caster with one land sacrifices it and the second prompt
// is skipped, and the search still happens, as CR 608.2c reads —
// and the search is a real prompt over the library's basic land
// cards, up to four, put onto the battlefield tapped, then a
// shuffle.
//
// The printed "then" is the real one since #1019: the two sacrifice
// prompts are one run and the search is its continuation, so the
// basics are put onto the battlefield after the lands have gone. It
// used to be queued alongside them, because the sacrifice prompt had
// no continuation to hang it on.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "dc48079a-b1c4-4c43-a989-418c78a264ec",
		Name:         "Planar Engineering",
		Purpose:      game.Purpose{SearchesLibrary: true},
		Completeness: effects.CompletenessFull,
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.B33SacrificeLandsThenSearchBasicsTapped(item, ctx, 2, 4)
		},
	})
}
