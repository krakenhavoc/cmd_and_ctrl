package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Diabolic Formula — Enchantment {U}{B} (Alchemy: Ikoria remix, S82 GAP7 f204,
// #6479):
//
//	"Whenever one or more instant and/or sorcery cards leave your graveyard,
//	 conjure a random creature card with mana value X onto the battlefield,
//	 where X is the greatest mana value among those cards."
//
// One trigger per batch of cards leaving together (CR 603.2c); the cards are asked
// of what they were in the graveyard (CR 603.10a) and X is read over the whole batch
// as the trigger resolves. The creature is a random card of the C2 catalog (S7-17,
// game/random_catalog_card.go); with none of that mana value nothing is conjured.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ac3b05d5-80d9-420c-a456-af3fb938741a",
		Name:         "Diabolic Formula",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.GraveyardMovesOnly(effects.WheneverInstantsOrSorceriesLeaveYourGraveyard("Diabolic Formula — conjure a random creature card with mana value X onto the battlefield, where X is the greatest mana value among those cards",
				effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					_, err := effects.ConjureRandomCardFor(ctx, ctx.Controller(), game.ZoneBattlefield, false,
						effects.RandomCreatureWithManaValue(effects.GreatestManaValueLeavingYourGraveyardInBatch(ctx)))
					return err
				})))),
		},
	})
}
