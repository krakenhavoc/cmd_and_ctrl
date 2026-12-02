package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Aether Membrane — Creature — Wall {1}{R}{R}, 0/5 (Planar Chaos, #5595, S82
// gap batch d081):
//
//	"Defender; reach
//	 Whenever this creature blocks a creature, return that creature to its
//	 owner's hand at end of combat."
//
// Wall of Tears' block trigger (OldB749WheneverThisBlocksReturnItAtEndOfCombat):
// once per attacker blocked, a delayed trigger at the end of combat step that
// returns it only if it is still that object. Defender and reach are printed
// keywords.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "5efea57b-937d-46ac-999e-490316e0f820",
		Name:            "Aether Membrane",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"defender", "reach"},
		Triggered:       []game.TriggeredAbility{effects.OldB749WheneverThisBlocksReturnItAtEndOfCombat("Aether Membrane")},
	})
}
