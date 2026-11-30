package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Planar Gate — Artifact {6} (Legends, S82 OLD batch 883, #5639):
//
//	"Creature spells you cast cost {2} less to cast."
//
// A cost reduction of generic mana over the controller's creature spells
// (CR 601.2f); it can't take the colored part of a cost.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "632f1034-d2ad-432a-a79a-4bd1307be24a",
		Name:         "Planar Gate",
		Completeness: effects.CompletenessFull,
		CostModifiers: []game.CostModifier{
			effects.CostsLess(2, "Creature spells you cast cost {2} less to cast.",
				effects.YourSpell(), effects.CreatureSpell()),
		},
	})
}
