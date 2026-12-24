package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Rancid Earth — Sorcery {1}{B}{B} (Torment, #5612):
//
//	"Destroy target land.
//	 Threshold — If there are seven or more cards in your graveyard, instead
//	 destroy that land and Rancid Earth deals 1 damage to each creature and
//	 each player."
//
// The land is destroyed either way; threshold is read as the spell resolves
// (CR 608.2c), with Rancid Earth itself still on the stack and so not yet in
// the graveyard. The damage is one event to every creature and every player
// (CR 120.2). If the target land is illegal on resolution the whole spell
// does nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c1972a20-5308-4ee4-b234-751b805d30e4",
		Name:         "Rancid Earth",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPermanent("target land", effects.Land()),
		Purpose:      game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, Amount: 1, Partial: true}, DamagesUntargetedPlayer: true},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if len(ctx.LegalTargets()) == 0 {
				return nil
			}
			if err := effects.DestroyFirstLegalTarget(ctx.Game, item); err != nil {
				return err
			}
			if !effects.FraThresholdMet(ctx.Game, ctx.Controller()) {
				return nil
			}
			return effects.B23DamageEachCreatureAndEachPlayer(ctx, 1)
		},
	})
}
