package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

const virulentSliverGrant = "virulent-sliver/poisonous"

// Virulent Sliver — Creature — Sliver {G}, 1/1 (Secret Lair Drop):
//
//	"All Sliver creatures have poisonous 1. (Whenever a Sliver deals combat damage to a
//	 player, that player gets a poison counter. A player with ten or more poison counters
//	 loses the game.)"
//
// Poisonous N is a triggered ability (CR 702.70a): "Whenever this creature deals combat
// damage to a player, that player gets N poison counters." It is granted to every Sliver
// creature as that trigger (ADR 0093), one per Sliver that connects, put by the Sliver's
// controller on the damaged player, who loses at ten or more poison counters (CR 704.5c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "767c896d-4ff6-4cd4-b3a4-80179e84e1cd",
		Name:         "Virulent Sliver",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: virulentSliverGrant,
			Triggered: []game.TriggeredAbility{
				effects.On(game.EventDealDamage, effects.ThisDealtCombatDamageToAPlayer,
					"Poisonous 1 — that player gets a poison counter",
					func(g *game.Game, item *game.StackItem) error {
						victim := item.Trigger.Event.Target
						if g.PlayerByIDForEffect(victim) == nil {
							return nil
						}
						return g.AddPlayerCounterByForEffect(item.Controller, victim, game.CounterPoison, 1)
					}),
			},
			Text: "Poisonous 1 (Whenever this creature deals combat damage to a player, that player gets a poison counter.)",
		}},
		Static: []game.StaticAbility{
			effects.TribalAbilityGrant(effects.TribeFilter{Tribes: []string{"Sliver"}}, virulentSliverGrant),
		},
	})
}
