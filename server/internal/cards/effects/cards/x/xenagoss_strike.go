package cardsx

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Xenagos's Strike — Sorcery, no mana cost (Theros boss deck "Face the Hydra"
// companion, tdag, #6479):
//
//	"Xenagos's Strike deals 4 damage to each player."
//
// One simultaneous damage event to every player still in the game.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7dba798b-170c-4176-8c35-fb01778e1ff5",
		Name:         "Xenagos's Strike",
		Completeness: effects.CompletenessFull,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return ctx.Game.DamageInstanceForEffect(func() error {
				for _, p := range ctx.Game.Seats {
					if p == nil || p.Eliminated {
						continue
					}
					if err := (effects.DealDamage{Source: ctx.Source(), Target: p.ID, Amount: 4}).Apply(ctx); err != nil {
						return err
					}
				}
				return nil
			})
		},
	})
}
