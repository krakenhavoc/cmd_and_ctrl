package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Garbage Elemental — Creature — Elemental {4}{R}, 6/5 (Unstable, the
// last strike and battalion variant; GAP8 seam S8-17, #6479):
//
//	"Last strike (This creature deals combat damage after creatures
//	 without last strike.)
//	 Battalion — Whenever this creature and at least two other creatures
//	 attack, target creature can't block this turn."
//
// Last strike is the engine's last-strike combat damage step (S8-17).
// Battalion is Boros Strike-Captain's group test (BattalionAttack); the
// restriction is Firefist Striker's, ending in the cleanup step.
//
// No simplification.
func init() {
	const label = "Garbage Elemental — target creature can't block this turn (battalion)"
	effects.Register(effects.Spec{
		OracleID:        "f6900374-1862-4195-9e12-c2592f4b9b8f",
		Name:            "Garbage Elemental",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"last strike"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.On(game.EventAttack, effects.BattalionAttack, label, effects.TargetCreatureCantBlockThisTurn(label)),
				effects.TargetCreature("target creature")),
		},
	})
}
