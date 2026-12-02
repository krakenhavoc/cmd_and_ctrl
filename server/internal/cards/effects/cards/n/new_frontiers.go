package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// New Frontiers — Sorcery {X}{G} (Odyssey, S82 gap batch d017, #5613):
//
//	"Each player may search their library for up to X basic land cards and put
//	 them onto the battlefield tapped. Then each player who searched their
//	 library this way shuffles."
//
// Each player in turn order from the active player (CR 101.4) makes their own
// "may" search for up to X basic land cards, which enter tapped; a player who
// searched shuffles.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "71362163-2ac3-4f8b-86b9-34fe083e2095",
		Name:         "New Frontiers",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			x := ctx.X()
			if x <= 0 {
				return nil
			}
			for _, p := range effects.ApnapOrder(ctx.Game, effects.TablePlayers(ctx)) {
				if err := (effects.SearchLibrary{
					Player:        p,
					Predicate:     effects.IsBasicLand,
					Dest:          game.ZoneBattlefield,
					TappedOnEntry: true,
					Limit:         x,
					UpTo:          true,
					Optional:      true,
					Shuffle:       true,
					Reason:        "New Frontiers — up to X basic land cards onto the battlefield tapped",
				}).Apply(ctx); err != nil {
					return err
				}
			}
			return nil
		},
	})
}
