package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Chimney Goyf — Creature — Lhurgoyf Imp {4}{B}, */1+* (Mystery Booster 2
// playtest, S82 gap7 f037, #6479):
//
//	"Flying
//	 Chimney Goyf's power is equal to the number of card types among cards in
//	 all graveyards and its toughness is equal to that number plus 1.
//	 When Chimney Goyf dies, target opponent puts a card from their hand on top
//	 of their library."
//
// Barrowgoyf's characteristic-defining ability, the same layer 7a self-only
// static reading game.DistinctCardTypesInAllGraveyards. The death trigger
// targets an opponent, who chooses the card they put back (Widespread Panic's
// put-back); an empty hand puts nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "e1731049-9c1e-411f-86ae-5240c9010926",
		Name:            "Chimney Goyf",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Static: []game.StaticAbility{{
			Label:    "Power is equal to the number of card types among cards in all graveyards, and its toughness is that number plus 1.",
			Layer:    game.Layer7PT,
			SubLayer: game.SubLayer7A_CDA,
			AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.InstanceID == source.InstanceID
			},
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, _ *game.Card) {
				n := game.DistinctCardTypesInAllGraveyards(g)
				c.Power = n
				c.Toughness = n + 1
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisDies("Chimney Goyf — target opponent puts a card from their hand on top of their library",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetPlayer || !ctx.IsTargetLegal(item.Targets[0]) {
						return nil
					}
					return effects.PutFromHandOnTopInAnyOrder{
						Player: item.Targets[0].ID,
						N:      1,
						Label:  "Chimney Goyf — put a card from your hand on top of your library",
					}.Apply(ctx)
				}),
				effects.TargetPlayer("target opponent", effects.Opponent())),
		},
	})
}
