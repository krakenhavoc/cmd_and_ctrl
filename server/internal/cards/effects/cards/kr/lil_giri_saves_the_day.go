package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Li'l Giri Saves the Day — Plane — Secret Lair (Secret Lair planes, GAP7
// seam S7-02, #6479):
//
//	"Legendary Food tokens you control have hexproof and indestructible.
//	 When you planeswalk to this plane, create Li'l Giri, a legendary 1/1
//	 colorless Food Warrior artifact creature token.
//	 Whenever chaos ensues, put X +1/+1 counters on target legendary
//	 artifact creature you control, where X is the number of times you've
//	 rolled the planar die this turn."
//
// A plane (ADR 0216 slice 4); "you" is the planar controller. The static
// is a layer-6 grant to the legendary Food tokens the planar controller
// controls. X counts every roll of the planar die by the planar controller
// this turn (the special action and an effect's roll), read as the chaos
// ability resolves; chaos from an effect on a turn with no roll puts none.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5b35fbd0-65a0-4973-b2c9-841b11c0d426",
		Name:         "Li'l Giri Saves the Day",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Label: "Legendary Food tokens you control have hexproof and indestructible.",
			Layer: game.Layer6Ability,
			AppliesTo: func(target *game.Card, g *game.Game, source *game.Card) bool {
				return target.Controller == source.Controller && target.IsToken() && target.IsLegendary() && effects.FoodFor(g, source.Controller, *target)
			},
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				c.Abilities = game.AppendKeywordAbility(c.Abilities, "hexproof")
				c.Abilities = game.AppendKeywordAbility(c.Abilities, "indestructible")
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.WhenYouPlaneswalkToThis("Li'l Giri Saves the Day — create Li'l Giri",
				effects.Do(effects.CreateToken{Template: effects.S702LilGiriToken(), N: 1})),
			effects.Targeting(effects.WheneverChaosEnsues("Li'l Giri Saves the Day — put X +1/+1 counters on target legendary artifact creature you control",
				func(g *game.Game, item *game.StackItem) error {
					x := g.PlanarDieRolledThisTurnByForEffect(item.Controller)
					ctx := effects.NewContext(g, item)
					for _, id := range effects.LegalTargetCardIDs(ctx) {
						if x > 0 {
							if err := (effects.AddCounter{Target: id, Kind: game.CounterPlusOne, N: x}).Apply(ctx); err != nil {
								return err
							}
						}
					}
					return nil
				}),
				effects.TargetCreature("target legendary artifact creature you control", effects.Legendary(), effects.Artifact(), effects.YouControl())),
		},
	})
}
