package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Potential Horizon — Land (Alchemy: Edge of Eternities, S82 GAP7 f096,
// #6479):
//
//	"If you were the starting player, this land enters tapped.
//	 {T}, Sacrifice this land: Search your library for a land card with a
//	 basic land type, put it onto the battlefield, then shuffle."
//
// The entry replacement reads game.StartingSeat as the land enters
// (CR 614.1c). The ability's costs are paid as it is activated, so the land
// is gone when the search resolves; the fetched land (any land card with a
// basic land type, shocks and duals included) enters untapped, and the
// library is shuffled whether or not a land was found (CR 701.23).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2f231560-0222-4916-a91c-1b7cd744c494",
		Name:         "Potential Horizon",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{
			effects.EntersTappedUnless(func(g *game.Game, src *game.Card) bool {
				return !effects.OldF096WasStartingPlayer(g, src.Controller)
			}),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}, Sacrifice this land: Search your library for a land card with a basic land type, put it onto the battlefield, then shuffle.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.TapCost(), effects.SacrificeThis()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				return effects.SearchLibrary{
					Player:    ctx.Controller(),
					Predicate: effects.HasABasicLandType,
					Dest:      game.ZoneBattlefield,
					Limit:     1,
					Shuffle:   true,
					Reason:    "Potential Horizon — search for a land card with a basic land type",
				}.Apply(ctx)
			},
		}},
	})
}
