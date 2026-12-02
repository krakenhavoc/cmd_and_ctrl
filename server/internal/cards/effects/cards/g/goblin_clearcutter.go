package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Goblin Clearcutter — Creature — Goblin {3}{R}, 3/3 (Legions, S82 OLD gap batch
// d033, #5609):
//
//	"{T}, Sacrifice a Forest: Add three mana in any combination of {R} and/or
//	 {G}."
//
// Orcish Lumberjack's mana ability (SacrificeAForestForThreeRG): a tap and a
// sacrifice of any Forest, producing three {R|G} slots. A tap on a creature, so
// summoning sickness applies.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:      "08a01139-1b1e-4a32-bb00-3a9660cce1ef",
		Name:          "Goblin Clearcutter",
		Completeness:  effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{effects.SacrificeAForestForThreeRG()},
	})
}
