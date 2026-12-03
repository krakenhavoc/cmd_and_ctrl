package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Arming Gala — Enchantment {3}{G}{W} (Alchemy: Streets of New Capenna,
// S82 GAP7 f129, #6479):
//
//	"At the beginning of your end step, creatures you control and creature
//	 cards in your hand, library, and graveyard perpetually get +1/+1."
//
// Each creature on the battlefield and each creature card in the three zones
// is fixed as the trigger resolves and gets a perpetual +1/+1 of its own (S7-04),
// so a card drawn later is already bigger.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "78d42196-999c-449b-9b9c-b10f03f51273",
		Name:         "Arming Gala",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourEndStep("Arming Gala — creatures you control and creature cards in your hand, library, and graveyard perpetually get +1/+1",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					ids := effects.Gap7F128YourCreatures(ctx)
					ids = append(ids, effects.Gap7F128YourCardsInZones(g, item.Controller, func(c game.Card) bool { return c.IsCreature() }, true, true, true)...)
					return effects.Gap7F128PerpetuallyEach(ctx, ids, game.ModifyPTMod(1, 1))
				}),
		},
	})
}
