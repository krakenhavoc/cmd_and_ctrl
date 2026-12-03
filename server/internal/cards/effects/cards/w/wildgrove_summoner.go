package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wildgrove Summoner — Creature — Treefolk Druid {2}{G}{G}{G}, 4/7 (Alchemy:
// Lorwyn Eclipsed, S82 GAP7 f122, #6479):
//
//	"When this creature enters, Forest cards in your hand and library
//	 perpetually become 3/4 Treefolk creatures in addition to their other
//	 types and gain reach and haste.
//	 When this creature dies, seek two Forest cards and put them onto the
//	 battlefield."
//
// One perpetual change to each Forest card in the hand and the library (S7-04):
// it becomes a creature and a Treefolk in addition to its types, has base
// power and toughness 3/4 and gains reach and haste. The death trigger seeks
// (S7-03) two Forest cards onto the battlefield, a Forest being any card with
// that land type.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4125f0ff-db61-4284-b133-4c0d7b5acc9f",
		Name:         "Wildgrove Summoner",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Wildgrove Summoner — Forest cards in your hand and library perpetually become 3/4 Treefolk creatures and gain reach and haste",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					forest := ctx.TextSubtype("Forest")
					isForest := func(c game.Card) bool { return c.HasSubtype(forest) }
					mods := append([]game.Mod{game.AddTypesMod("Creature"), game.AddSubtypesMod(ctx.TextSubtype("Treefolk"))}, game.SetBasePTMods(3, 4)...)
					mods = append(mods, game.AddKeywordsMod("reach", "haste"))
					for _, zone := range []game.ZoneKind{game.ZoneHand, game.ZoneLibrary} {
						if err := effects.Gap7F122PerpetuallyEach(ctx, effects.Gap7F122ZoneCards(g, ctx.Controller(), zone, isForest), mods...); err != nil {
							return err
						}
					}
					return nil
				}),
			effects.WhenThisDies("Wildgrove Summoner — seek two Forest cards and put them onto the battlefield",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					forest := ctx.TextSubtype("Forest")
					return effects.Seek{N: 2, Match: func(c game.Card) bool { return c.HasSubtype(forest) }, Dest: game.ZoneBattlefield}.Apply(ctx)
				}),
		},
	})
}
