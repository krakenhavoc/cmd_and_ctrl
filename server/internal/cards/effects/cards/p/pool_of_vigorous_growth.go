package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Pool of Vigorous Growth — Artifact {1}{G} (Alchemy: Jumpstart 2021, S82 GAP7
// f203, #6479):
//
//	"{X}, {T}, Discard a card: Create a token that's a copy of a random creature
//	 card with mana value X. Activate only as a sorcery."
//
// The card is drawn from the C2 catalog (S7-17, game/random_catalog_card.go) by
// the keyed pick stream, and the token takes its printed values as any token
// copy of a card outside the game does (CR 707.2). X is the value paid. With no
// catalog creature of that mana value the cost is still paid and no token is
// made.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f1304825-b424-4bb8-8d29-a9f1b1fa163b",
		Name:         "Pool of Vigorous Growth",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		Activated: []effects.ActivatedAbility{{
			Label:        "{X}, {T}, Discard a card: Create a token that's a copy of a random creature card with mana value X. Activate only as a sorcery.",
			Cost:         effects.Plus(effects.ManaCost("{X}"), effects.TapCost(), effects.DiscardACard()),
			SorcerySpeed: true,
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				return effects.CreateTokenCopyOfRandomCatalogCard(ctx, effects.RandomCreatureWithManaValue(ctx.X()))
			},
		}},
	})
}
