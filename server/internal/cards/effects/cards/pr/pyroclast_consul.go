package cardspr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Pyroclast Consul — Creature — Elemental Shaman {3}{R}{R}, 3/3 (Morningtide, #5592):
//
//	"Kinship — At the beginning of your upkeep, you may look at the top card of
//	 your library. If it shares a creature type with this creature, you may
//	 reveal it. If you do, this creature deals 2 damage to each creature."
//
// Kinship is OldD059Kinship; the reward is one damage instruction from the Consul
// to every creature on the battlefield, itself included, read as the ability
// resolves (CR 608.2). A Consul that has left deals it as it last existed (CR
// 608.2h).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "095ec64c-390a-4d21-a29c-590e0147938e",
		Name:         "Pyroclast Consul",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, Amount: 2}},
		Triggered: []game.TriggeredAbility{
			effects.OldD059Kinship("Pyroclast Consul", "may/old-d059-pyroclast-consul-reveal", func(ctx *effects.Context) error {
				var ids []uuid.UUID
				for _, c := range ctx.Game.BattlefieldCardsForEffect() {
					if c.IsCreature() {
						ids = append(ids, c.InstanceID)
					}
				}
				if len(ids) == 0 {
					return nil
				}
				return ctx.Game.DealDamageEachKeyedForEffect(ctx.Source(), ids, 2, game.KeyedTail{})
			}),
		},
	})
}
