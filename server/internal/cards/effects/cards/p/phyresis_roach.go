package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Phyresis Roach — Creature — Phyrexian Insect {G}, 1/1 (Alchemy: Phyrexia,
// S82 GAP7 f128, #6479):
//
//	"Toxic 1
//	 Whenever Phyresis Roach deals combat damage to a player, Insects you
//	 control and Insect cards in your graveyard, hand, and library
//	 perpetually gain toxic 1."
//
// Toxic is cumulative (ADR 0056), so each trigger adds another toxic 1: the
// change goes on as a perpetual keyword grant that is not deduplicated
// (AddKeywordsMod), on the battlefield and in the three other zones, and it
// is the card's own from then on. The Insects are fixed as it resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "4f0bbe85-0893-48ec-bb97-452c750edae3",
		Name:            "Phyresis Roach",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"toxic 1"},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisDealsCombatDamageToAPlayer("Phyresis Roach — Insects you control and Insect cards in your graveyard, hand, and library perpetually gain toxic 1",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					insect := ctx.TextSubtype("Insect")
					ids := effects.Gap7F128YourCardsInZones(g, item.Controller, func(c game.Card) bool { return c.IsCreature() && c.HasSubtype(insect) }, true, true, true)
					for _, c := range g.BattlefieldCardsForEffect() {
						if c.Controller == item.Controller && c.IsCreature() && c.HasSubtype(insect) {
							ids = append(ids, c.InstanceID)
						}
					}
					return effects.Gap7F128PerpetuallyEach(ctx, ids, game.AddKeywordsMod("toxic 1"))
				}),
		},
	})
}
