package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Savage Twister — Sorcery {X}{R}{G} (Commander 2018, S82 older-set gap c008, #5526):
//
//	"Savage Twister deals X damage to each creature."
//
// Earthquake's sweep without the players: the creatures are snapshotted before the
// first point lands and every one takes X as a single damage event (CR 120.3). X of
// zero deals nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5268518e-7631-4149-8eea-c2475b9b14df",
		Name:         "Savage Twister",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		Purpose:      game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, AmountIsX: true}},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			x := ctx.X()
			if x <= 0 {
				return nil
			}
			return ctx.Game.DamageInstanceForEffect(func() error {
				return effects.DamageEachMatching(ctx, effects.Creature(), x)
			})
		},
	})
}
