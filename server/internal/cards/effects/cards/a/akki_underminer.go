package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Akki Underminer — Creature — Goblin Rogue Shaman {3}{R}, 1/1 (Champions of
// Kamigawa, S82 #5603):
//
//	"Whenever this creature deals combat damage to a player, that player
//	 sacrifices a permanent of their choice."
//
// Demon of Wailing Agonies' edict over any permanent: the player the
// creature hit, read off the damage event, chooses and sacrifices.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8358f65a-7572-430d-b4f0-4fba7a372bd9",
		Name:         "Akki Underminer",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.TriggerEdictOf(game.EdictEventTarget, effects.WheneverThisDealsCombatDamageToAPlayer("Akki Underminer — that player sacrifices a permanent of their choice",
				func(g *game.Game, item *game.StackItem) error {
					victim := effects.NewContext(g, item).Trigger().Event.Target
					if g.PlayerByIDForEffect(victim) == nil {
						return nil
					}
					g.PlayerSacrificesForEffect(item.SourceCardID, victim, effects.SacrificeSpec("a permanent"),
						"Akki Underminer — sacrifice a permanent")
					return nil
				})),
		},
	})
}
