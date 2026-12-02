package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Crazed Firecat — Creature — Elemental Cat {5}{R}{R}, 4/4 (Torment, S82 gap d002,
// #5612):
//
//	"When this creature enters, flip a coin until you lose a flip. Put a +1/+1
//	 counter on this creature for each flip you won."
//
// Okaun's flip-until-you-lose chain, ending in the counters.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ba7cc6be-e575-4592-ada7-bbad3ae2225b",
		Name:         "Crazed Firecat",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Crazed Firecat — flip a coin until you lose a flip; put a +1/+1 counter on it for each flip you won",
				effects.S82OldD002FirecatFlips("Crazed Firecat — call the coin flip (flip until you lose)")),
		},
	})
}
