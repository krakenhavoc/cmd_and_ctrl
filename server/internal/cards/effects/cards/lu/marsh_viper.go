package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Marsh Viper — Creature — Snake {3}{G}, 1/2 (The Dark, S82 OLD b857, #5638):
//
//	"Whenever this creature deals damage to a player, that player gets two poison counters."
//
// Combat or not: any damage the Snake deals to a player, one trigger per damage
// event, and the damaged player (not its controller's opponent list) gets the
// counters (CR 122.1f).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5249df56-7571-46c0-882e-cf88e452fb4d",
		Name:         "Marsh Viper",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventDealDamage, effects.ThisDealtDamageToAPlayer,
				"Marsh Viper — that player gets two poison counters", effects.VirulentSilencerPoison),
		},
	})
}
