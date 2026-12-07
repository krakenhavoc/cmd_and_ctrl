package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Bear Force Pilot Runner — Legendary Creature — Bear Pilot Gamer {1}{G},
// 2/2 (Unknown Event, #6479):
//
//	"When The Bear Force Pilot Runner enters, create a 0/0 colorless Vehicle
//	 artifact token with flying, "This creature gets +1/+1 for each Bear you
//	 control," and crew 2.
//	 Ready to run (You can have two commanders if both have ready to run.)"
//
// Ready to run is a deck-construction rule (internal/deck,
// commander_variants.go); in play it does nothing, as printed. The Vehicle is
// BearForceVehicleToken: a Vehicle is a creature only while crewed (CR 301.7),
// and the Runner itself is a Bear, so it can crew it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "cae2a057-95fe-46de-a479-a40c4b3a4b9d",
		Name:         "The Bear Force Pilot Runner",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("The Bear Force Pilot Runner — create a 0/0 Vehicle token with flying, +1/+1 for each Bear you control and crew 2",
				effects.Do(effects.CreateToken{Template: effects.BearForceVehicleToken(), N: 1})),
		},
	})
}
