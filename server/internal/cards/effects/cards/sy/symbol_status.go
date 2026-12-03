package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Symbol Status — Sorcery {2}{G}{G} (Unhinged, #6479 f163):
//
//	"Create a 1/1 colorless Expansion-Symbol creature token for each
//	 different expansion symbol among permanents you control."
//
// A permanent's expansion symbol is the set of the printing its card shows
// (game.PrintedFacts, S7-10); two printings from one set show the same symbol,
// and a token or a copy, which has no printing, shows none. The count is taken
// as the spell resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ec6390e5-a684-4d44-b155-dd37c7f1968b",
		Name:         "Symbol Status",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			n := len(effects.PrintedExpansionSymbols(ctx.Game, item.Controller))
			if n == 0 {
				return nil
			}
			return effects.CreateToken{Template: effects.TokenCard("1/1 colorless Expansion-Symbol"), N: n}.Apply(ctx)
		},
	})
}
