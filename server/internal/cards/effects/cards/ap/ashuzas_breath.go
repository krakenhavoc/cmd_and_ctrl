package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ashuza's Breath — Sorcery {1}{R} (Astral, digital):
//
//	"For each creature, choose a number from 0 to 2 at random. Ashuza's
//	 Breath deals that much damage to that creature."
//
// Every creature on the battlefield as the spell resolves, anyone's, is dealt
// 0, 1 or 2 damage, each number drawn separately and equally likely from the
// keyed pick stream in battlefield order. The damage is dealt at once, as one
// damage instance (CR 120.3), by the spell.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9ccbc379-05bc-4359-b1f6-3a022ae37a1e",
		Name:         "Ashuza's Breath",
		Completeness: effects.CompletenessFull,
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			var creatures []game.Card
			for _, c := range ctx.Game.BattlefieldCardsForEffect() {
				if c.IsCreature() {
					creatures = append(creatures, c)
				}
			}
			amounts := make([]int, len(creatures))
			for i := range creatures {
				amounts[i] = effects.OldF091RandomIndex(ctx, 3)
			}
			return ctx.Game.DamageInstanceForEffect(func() error {
				for i, c := range creatures {
					if amounts[i] <= 0 {
						continue
					}
					if err := (effects.DealDamage{Source: item.SourceCardID, Target: c.InstanceID, Amount: amounts[i]}).Apply(ctx); err != nil {
						return err
					}
				}
				return nil
			})
		},
	})
}
