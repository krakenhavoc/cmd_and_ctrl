package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Complaints Clerk — {3}{W} Creature — Sloth Beast Employee 3/3 (Unfinity, S82
// #6479):
//
//	"When this creature enters, open an Attraction. (Put the top card of your
//	 Attraction deck onto the battlefield.)
//	 Whenever you roll a 1, create a 1/1 white Clown Robot artifact creature
//	 token."
//
// The open is the Employees' common line; the roll trigger reads each die's
// result (WheneverYouRollAResultOf).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "018627e1-ba32-4452-b3d1-6c2a39759aff",
		Name:         "Complaints Clerk",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEntersOpenAnAttraction("Complaints Clerk"),
			effects.WheneverYouRollAResultOf(1, "Complaints Clerk — create a 1/1 white Clown Robot artifact creature token",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 white Clown Robot artifact"), N: 1})),
		},
	})
}
