package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Kamahl's Sledge — Sorcery {5}{R}{R} (Torment, S82 gap d004, #5612):
//
//	"Kamahl's Sledge deals 4 damage to target creature.
//	 Threshold — If there are seven or more cards in your graveyard, instead
//	 Kamahl's Sledge deals 4 damage to that creature and 4 damage to that creature's
//	 controller."
//
// Threshold is read as the spell resolves (it is on the stack, not in the
// graveyard); the creature's controller is read before the damage, so a creature
// the damage kills still names them.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "defa9b92-4b54-4b00-852e-6c5ec4015643",
		Name:         "Kamahl's Sledge",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		Purpose:      effects.DamagingUntargetedPlayer(effects.ForTargets(effects.DamageToTarget(0, 4))),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			id := effects.FirstLegalBattlefieldTarget(ctx)
			c, ok := ctx.Game.LookupCardForEffect(id)
			if !ok {
				return nil
			}
			controller := c.Controller
			threshold := effects.FraThresholdMet(ctx.Game, ctx.Controller())
			if err := (effects.DealDamage{Source: ctx.Source(), Target: id, Amount: 4}).Apply(ctx); err != nil {
				return err
			}
			if !threshold {
				return nil
			}
			return effects.DealDamage{Source: ctx.Source(), Target: controller, Amount: 4}.Apply(ctx)
		},
	})
}
