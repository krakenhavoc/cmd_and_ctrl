package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Snake Cult Initiation — Enchantment — Aura {3}{B} (Future Sight, #5594):
//
//	"Enchant creature
//	 Enchanted creature has poisonous 3. (Whenever it deals combat damage to a
//	 player, that player gets three poison counters. A player with ten or more
//	 poison counters loses the game.)"
//
// Poisonous N is a triggered ability (CR 702.70a), here granted to the host as
// that trigger (Virulent Sliver's shape, ADR 0093): it fires on the host's
// combat damage to a player, whoever controls the Aura, and the poison is
// given by the host's controller to the damaged player. It is lost with the
// Aura.
//
// No simplification.
func init() {
	const grant = "snake-cult-initiation/poisonous-3"
	effects.Register(effects.Spec{
		OracleID:     "b6a64b19-e312-4e98-91bd-3bedca84eed3",
		Name:         "Snake Cult Initiation",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Grants: []effects.AbilityGrant{{
			Key: grant,
			Triggered: []game.TriggeredAbility{
				effects.On(game.EventDealDamage, effects.ThisDealtCombatDamageToAPlayer,
					"Poisonous 3 — that player gets three poison counters",
					func(g *game.Game, item *game.StackItem) error {
						victim := item.Trigger.Event.Target
						if g.PlayerByIDForEffect(victim) == nil {
							return nil
						}
						return g.AddPlayerCounterByForEffect(item.Controller, victim, game.CounterPoison, 3)
					}),
			},
			Text: "Poisonous 3 (Whenever this creature deals combat damage to a player, that player gets three poison counters.)",
		}},
		Static: []game.StaticAbility{effects.GrantAbilitiesToAttached(grant)},
	})
}
