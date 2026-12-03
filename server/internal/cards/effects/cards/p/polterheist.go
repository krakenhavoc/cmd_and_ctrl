package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Polterheist — Creature — Spirit {1}{B}{R}, 3/3 (Alchemy: Duskmourn):
//
//	"Ward—Pay 3 life.
//	 Whenever this creature attacks, heist target opponent's library."
//
// Ward is WardLife(3); the attack trigger is the heist (heist.go, S7-05).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "dbf193a5-c131-4073-b6a7-1768260f136e",
		Name:         "Polterheist",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Ward(effects.WardLife(3), "Polterheist — ward, pay 3 life"),
			effects.Targeting(
				effects.WheneverThisAttacks("Polterheist — heist target opponent's library", effects.Do(effects.Heist{})),
				effects.HeistTargetOpponent(),
			),
		},
	})
}
