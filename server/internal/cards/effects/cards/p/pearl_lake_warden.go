package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Pearl Lake Warden // Nesting Instinct — Alchemy: Tarkir: Dragonstorm, an
// omen card (CR 720; S82 seam S8-09, #6479):
//
//	Pearl Lake Warden — Creature — Dragon {3}{U}, 4/5
//	  "As long as this card is the top card of your library, you may look at
//	   it any time and you may cast it.
//	   Flying"
//	Nesting Instinct — Sorcery — Omen {2}{G}
//	  "Seek a land card and put it onto the battlefield. (Then shuffle this
//	   card into its owner's library.)"
//
// The first line functions from its owner's library (CR 113.6b,
// CastableFromLibraryTop): while the card is on top its owner sees it and
// may cast it from there, either half, at that half's timing and price.
// The Dragon under the bare oracle ID, the Omen under "<oracle>#1"; the
// shuffle is the engine's (game/omen.go). The seek puts the found land onto
// the battlefield untapped.
//
// No simplification.
func init() {
	const oracle = "d0d231f1-03b1-4896-9cee-2aa77e6f8a1e"
	effects.Register(effects.Spec{
		OracleID:               oracle,
		Name:                   "Pearl Lake Warden",
		Completeness:           effects.CompletenessFull,
		PrintedKeywords:        []string{"flying"},
		CastableFromLibraryTop: true,
	})
	effects.Register(effects.Spec{
		OracleID:     oracle + "#1",
		Name:         "Nesting Instinct",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Lands: 1, LandsUntapped: 1},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.Seek{N: 1, Match: func(c game.Card) bool { return c.IsLand() }, Dest: game.ZoneBattlefield}.Apply(ctx)
		},
	})
}
