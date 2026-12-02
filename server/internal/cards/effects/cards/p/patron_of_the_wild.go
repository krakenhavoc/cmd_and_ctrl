package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Patron of the Wild — Creature — Elf {G}, 1/1 (Legions, S82 OLD gap batch
// d035, #5609):
//
//	"Morph {2}{G} (You may cast this card face down as a 2/2 creature for {3}.
//	 Turn it face up any time for its morph cost.)
//	 When this creature is turned face up, target creature gets +3/+3 until end
//	 of turn."
//
// The trigger targets as it goes on the stack, after the turn-face-up special
// action; the target may be the Patron itself.
//
// No simplification.
func init() {
	const label = "Patron of the Wild — target creature gets +3/+3 until end of turn"
	effects.Register(effects.Spec{
		OracleID:         "7ba8ae5b-8025-40eb-969d-38a85eefe7d6",
		Name:             "Patron of the Wild",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{2}{G}")},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WhenThisIsTurnedFaceUp(label, effects.BoostTargetUntilEOT(label, 3, 3)),
				effects.TargetCreature("target creature")),
		},
	})
}
