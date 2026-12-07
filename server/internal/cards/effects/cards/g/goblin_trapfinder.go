package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Goblin Trapfinder — Creature — Goblin {R}, 1/1 (Alchemy Horizons: Baldur's
// Gate, S82 GAP8 g006, #6479):
//
//	"When this creature dies, seek a creature card with mana value 3 or
//	 less. That card perpetually gains haste, 'This spell costs {1} less to
//	 cast,' and 'At the beginning of your end step, sacrifice this
//	 creature.'"
//
// Seek (S7-03) puts a random matching card from the library into the hand.
// The three changes are perpetual (S7-04): haste is a keyword, the cost change
// is S7-04's perpetual cost kind (read by the cast pricer in every zone), and
// the end-step sacrifice is a bundle this card registers (ADR 0093), which
// works only on the battlefield. Nothing found, nothing happens.
//
// No simplification.
func init() {
	const key = "goblin-trapfinder/end-step-sacrifice"
	effects.Register(effects.Spec{
		OracleID:     "33f2ee84-67b6-4b34-8306-93ee3ea55f76",
		Name:         "Goblin Trapfinder",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: key,
			Triggered: []game.TriggeredAbility{
				effects.AtYourEndStep("Goblin Trapfinder's gift — sacrifice this creature", effects.SacrificeThisPermanentAtYourEndStep),
			},
			Text: "At the beginning of your end step, sacrifice this creature.",
		}},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisDies("Goblin Trapfinder — seek a creature card with mana value 3 or less; it perpetually gains haste, \"This spell costs {1} less to cast,\" and \"At the beginning of your end step, sacrifice this creature.\"",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					ids := effects.SeekPick(ctx, ctx.Controller(), func(c game.Card) bool {
						return c.IsCreature() && c.ManaValue() <= 3
					}, 1)
					if len(ids) == 0 {
						return nil
					}
					if err := g.TakeFromLibraryToHandKeyedForEffect(ctx.Controller(), ids, game.KeyedTail{}); err != nil {
						return err
					}
					return effects.PerpetuallyModifyCard(ctx, ids[0], game.AddKeywordsMod("haste"), game.PerpetualCostLessMod(1), game.GrantAbilitiesMod(key))
				}),
		},
	})
}
