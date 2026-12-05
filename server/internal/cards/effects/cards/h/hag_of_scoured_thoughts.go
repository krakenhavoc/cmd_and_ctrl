package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Hag of Scoured Thoughts — Creature — Hag Warlock {2}{B}, 2/2 (Alchemy
// Horizons: Baldur's Gate, S82 GAP7 f086, #6479):
//
//	"At the beginning of your upkeep, each opponent mills five cards. Then exile
//	 each opponent's graveyard."
//
// Two steps: each opponent's library mills five in APNAP order (the keyed
// each-player mill, one prompt at a time), and only once every mill has
// finished (CR 608.2c) each opponent's whole graveyard is exiled, the milled
// cards included.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e6b3028c-5ad6-4802-a414-3084ec02786e",
		Name:         "Hag of Scoured Thoughts",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Hag of Scoured Thoughts — each opponent mills five cards, then exile each opponent's graveyard",
				effects.Do(
					effects.Instruction(func(ctx *effects.Context) error {
						return effects.MillEachPlayerInTurn(ctx, ctx.Opponents(), effects.ConstantMill(5), game.KeyedTail{})
					}),
					effects.Instruction(func(ctx *effects.Context) error {
						for _, id := range effects.ApnapOrder(ctx.Game, ctx.Opponents()) {
							if err := effects.ExileGraveyardForEffect(ctx.Game, ctx.Item, id); err != nil {
								return err
							}
						}
						return nil
					}),
				)),
		},
	})
}
