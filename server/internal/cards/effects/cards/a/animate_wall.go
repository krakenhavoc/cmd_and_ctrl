package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Animate Wall — Enchantment — Aura {W} (Limited Edition Alpha, S82 OLD b897, #5642):
//
//	"Enchant Wall
//	 Enchanted Wall can attack as though it didn't have defender."
//
// The defender waiver (CR 702.3b) is written on the enchanted Wall, which
// keeps the keyword. The enchant clause is the Aura spell's target and the
// CR 704.5m check.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c7a6a165-b709-46e0-ae42-6f69a17c0621",
		Name:         "Animate Wall",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(effects.Subtype("Wall")),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Static: []game.StaticAbility{effects.DefenderWaiverStatic(
			"Enchanted Wall can attack as though it didn't have defender.", effects.AttachedToSource)},
	})
}
