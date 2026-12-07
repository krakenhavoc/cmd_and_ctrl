package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ass Whuppin' — Sorcery {1}{W}{B} (punh):
//
//	"Destroy target silver-bordered or acorn permanent in any game you
//	 can see from your seat."
//
// Built under the owner's Q23 reading (docs/rulings/un-readings.md,
// #6479): "in any game you can see from your seat" is this game, a
// silver border is Scryfall's border_color and acorn its security
// stamp, both read off the permanent's printing (game.PrintedFacts,
// S7-10). A token has no printing, so it is never a legal target.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "630fd1ec-0d1a-45b7-84ae-0b00a6112685",
		Name:            "Ass Whuppin'",
		Completeness:    effects.CompletenessFull,
		CaveatIsReading: true,
		Caveats:         []string{"Only permanents in this game can be targeted, and a permanent is silver-bordered or acorn when the printing it was added to the deck with is."},
		Targets:         effects.TargetPermanent("target silver-bordered or acorn permanent", effects.Or(effects.SilverBordered(), effects.AcornStamped())),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetCard {
				return nil
			}
			return effects.DestroyTarget{Target: item.Targets[0].ID}.Apply(ctx)
		},
	})
}
