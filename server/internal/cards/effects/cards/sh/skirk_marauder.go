package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Skirk Marauder — Creature — Goblin {1}{R}, 2/1 (Archenemy, S82 OLD gap batch
// c020, #5580):
//
//	"Morph {2}{R} (You may cast this card face down as a 2/2 creature for {3}.
//	 Turn it face up any time for its morph cost.)
//	 When this creature is turned face up, it deals 2 damage to any target."
//
// Morph is the keyword's face-down cast for {3} and the {2}{R} turn-up. The
// turned-face-up trigger is ordinary (WhenThisIsTurnedFaceUp), with the target
// chosen as it goes on the stack and the damage dealt by the Marauder. The
// ability is on the face-up creature only, so a Marauder that is cast face up
// never triggers.
//
// No simplification.
func init() {
	const name = "Skirk Marauder"
	effects.Register(effects.Spec{
		OracleID:         "8ba0e831-054a-4e01-92ed-2845bd2fa12f",
		Name:             name,
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{2}{R}")},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WhenThisIsTurnedFaceUp(name+" — it deals 2 damage to any target", effects.B33DamageChosenTargetFromSource(2)),
				effects.TargetAny()),
		},
	})
}
