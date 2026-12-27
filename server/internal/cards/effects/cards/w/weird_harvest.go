package cardsw

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Weird Harvest — Sorcery {X}{G}{G} (Onslaught, #5610):
//
//	"Each player may search their library for up to X creature cards, reveal
//	 those cards, put them into their hand, then shuffle."
//
// Jungle Wayfinder's every-player search to the hand: the caster first, then
// the others in turn order, each search that player's own "may" for up to X
// creature cards, revealed, with each library shuffled by its owner's search.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "76587fa5-29eb-480f-a865-480cd39b1da7",
		Name:         "Weird Harvest",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			x := ctx.X()
			if x <= 0 {
				return nil
			}
			players := append([]uuid.UUID{item.Controller}, effects.OtherPlayersInTurnOrder(ctx.Game, item.Controller)...)
			for _, p := range players {
				if err := (effects.SearchLibrary{
					Player:    p,
					Predicate: effects.IsCreatureCard,
					Dest:      game.ZoneHand,
					Limit:     x,
					Reveal:    true,
					Optional:  true,
					Shuffle:   true,
					Reason:    "Weird Harvest — up to X creature cards",
				}).Apply(ctx); err != nil {
					return err
				}
			}
			return nil
		},
	})
}
