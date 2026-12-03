package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Song of Seasons — Sorcery {1}{R}{G} (Alchemy: Tarkir: Dragonstorm, S82
// GAP7 batch f112, #6479):
//
//	"Seek a Mountain card, a Forest card, and a non-Mountain, non-Forest land
//	 card. Put one of them onto the battlefield and put one of them into your
//	 graveyard."
//
// See effects.S82F112SongOfSeasons: three seeks, no card found twice; the
// controller chooses which enters and which of the rest goes to the
// graveyard (a third stays in the hand). With fewer than three found the
// choices are over what was found.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "298c5cab-0fa8-40b4-9d6b-446207a9b4de",
		Name:         "Song of Seasons",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tutors: 3, Lands: 1},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.S82F112SongOfSeasons(ctx)
		},
	})
}
