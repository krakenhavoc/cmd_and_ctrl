package cardsa

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Abu Ja'far — Creature — Human {W}, 0/1 (Arabian Nights, S82 OLD batch 893, #5641):
//
//	"When this creature dies, destroy all creatures blocking or blocked by it. They can't be
//	 regenerated."
//
// The creatures are read from the Ja'far's last-known combat (CR 506.4, 608.2h): the attackers it was
// blocking and the blockers it was attacked by, each destroyed without regeneration (CR 701.19c)
// if still on the battlefield.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a2404d88-0621-49ae-9908-052c23a96ac6",
		Name:         "Abu Ja'far",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisDies("Abu Ja'far — destroy all creatures blocking or blocked by it",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					var ids []uuid.UUID
					for _, id := range effects.S82OldB378CombatPartners(ctx) {
						if !effects.OnBattlefield(g, id) {
							continue
						}
						ids = append(ids, id)
					}
					ctx.Game.DestroyPermanentsForEffect(ids, game.DestroyOptions{CantBeRegenerated: true})
					return nil
				}),
		},
	})
}
