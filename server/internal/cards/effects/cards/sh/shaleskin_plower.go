package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Shaleskin Plower — Creature — Beast {3}{R}, 3/2 (Legions, S82 OLD gap batch
// d036, #5609):
//
//	"Morph {4}{R} (You may cast this card face down as a 2/2 creature for {3}.
//	 Turn it face up any time for its morph cost.)
//	 When this creature is turned face up, destroy target land."
//
// The land is chosen as the trigger goes on the stack, after the turn-face-up
// special action; one that has left is skipped on resolution (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "859502df-127f-4577-88c0-923119d37b9d",
		Name:             "Shaleskin Plower",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{4}{R}")},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisIsTurnedFaceUp("Shaleskin Plower — destroy target land", effects.DestroyChosenPermanent),
				effects.TargetPermanent("target land", effects.Land())),
		},
	})
}
