package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Horror of Horrors — Enchantment {3}{B}{B} (Legends, S82 OLD b866, #5639):
//
//	"Sacrifice a Swamp: Regenerate target black creature. (The next time that
//	 creature would be destroyed this turn, instead tap it, remove it from
//	 combat, and heal all damage on it.)"
//
// Rootwater Alligator's Swamp sacrifice (any permanent you control with the
// Swamp land type, paid as it is activated, CR 602.2b) feeding Rushwood
// Herbalist's regeneration shield (CR 701.19a) on a target black creature.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b2e1a1c4-9147-4dfc-b202-c3d3f9c2d3dc",
		Name:         "Horror of Horrors",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "Sacrifice a Swamp: Regenerate target black creature.",
			Purpose: game.Purpose{Answers: game.AnswerSurvive},
			Cost:    effects.SacrificeN(1, "a Swamp", effects.Subtype("Swamp")),
			Targets: effects.TargetCreature("target black creature", effects.OfColor("B")),
			Effect:  effects.RegenerateTheTargetPermanent,
		}},
	})
}
