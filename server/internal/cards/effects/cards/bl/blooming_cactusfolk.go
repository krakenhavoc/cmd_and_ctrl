package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Blooming Cactusfolk — Creature — Plant Druid {3}{G}{G}, 5/5 (Alchemy:
// Outlaws of Thunder Junction, S82 GAP7 f128, #6479):
//
//	"Trample
//	 At the beginning of your end step, nonland cards in your hand
//	 perpetually gain 'This spell costs {1} less to cast.'"
//
// The gained ability is a bundle with a self cost modifier (ADR 0093, S7-04):
// a perpetual grant stays with the card in every zone, and
// game.SelfCostModifiersFor prices the card with each grant it has when it is
// cast, so grants made on two end steps are {2} less. The reduction takes
// generic mana only and stops at zero, as every reduction does (CR 601.2f).
//
// No simplification.
func init() {
	const key = "blooming-cactusfolk/costs-1-less"
	effects.Register(effects.Spec{
		OracleID:        "0b0fe873-78a5-4be9-bc32-a88bb6053f9e",
		Name:            "Blooming Cactusfolk",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample"},
		Grants: []effects.AbilityGrant{{
			Key:               key,
			SelfCostModifiers: []game.CostModifier{effects.CostsLess(1, "This spell costs {1} less to cast.")},
			Text:              "This spell costs {1} less to cast.",
		}},
		Triggered: []game.TriggeredAbility{
			effects.AtYourEndStep("Blooming Cactusfolk — nonland cards in your hand perpetually gain \"This spell costs {1} less to cast.\"",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					ids := effects.Gap7F128YourCardsInZones(g, item.Controller, func(c game.Card) bool { return !c.IsLand() }, true, false, false)
					return effects.Gap7F128PerpetuallyEach(ctx, ids, game.GrantAbilitiesMod(key))
				}),
		},
	})
}
