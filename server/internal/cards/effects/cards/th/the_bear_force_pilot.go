package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Bear Force Pilot — {1}{G} Legendary Creature — Bear Pilot 2/2 (Unknown
// Event, S82 gap7 f072, #6479):
//
//	"When The Bear Force Pilot enters the battlefield, create a 0/0 colorless
//	 artifact Vehicle token with flying, "This creature gets +1/+1 for each
//	 Bear you control," and crew 2."
//
// A Vehicle token template carrying a layer 7c count of the Bears its
// controller controls, flying and crew 2 (The Blackjack's crew ability).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "00bcada7-9028-4919-8de2-ddb74c1c7ef8",
		Name:         "The Bear Force Pilot",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("The Bear Force Pilot — create a 0/0 Vehicle token with flying, +1/+1 for each Bear and crew 2",
				effects.Do(effects.CreateToken{Template: effects.BearForcePilotVehicleToken(), N: 1})),
		},
	})
}
