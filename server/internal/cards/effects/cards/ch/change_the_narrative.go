package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Change the Narrative — Enchantment {1}{W}{U} (Alchemy: Reality Fracture;
// S82 GAP8 batch g061, seam S8-34, #6479):
//
//	"Planeswalker spells you cast cost {1} less to cast.
//	 At the beginning of your upkeep, conjure a random planeswalker card
//	 into your hand. It perpetually gains prismatic."
//
// The cost reduction is Oath of Ajani's. "A random planeswalker card" is
// drawn from the catalog's planeswalker cards (owner answer Q16, by the Q2
// (a) rule for random catalog picks: S7-17) on the keyed random stream, and
// it gains prismatic (S8-34) as it lands.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f8b624b2-2064-4be5-818e-7b40dd7eb994",
		Name:         "Change the Narrative",
		Completeness: effects.CompletenessFull,
		CostModifiers: []game.CostModifier{
			effects.CostsLess(1, "Planeswalker spells you cast cost {1} less to cast.",
				effects.YourSpell(), func(q game.CostQuery) bool { return q.Card.IsPlaneswalker() }),
		},
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Change the Narrative — conjure a random planeswalker card into your hand; it perpetually gains prismatic",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					ids, err := effects.ConjureRandomCardFor(ctx, ctx.Controller(), game.ZoneHand, false,
						game.CatalogCardFilter{CardType: "planeswalker"})
					if err != nil {
						return err
					}
					return effects.GainPrismatic(ctx, ids...)
				}),
		},
	})
}
