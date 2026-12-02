package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Enslaved Dwarf — Creature — Dwarf {R}, 1/1 (Torment, S82 gap d002, #5612):
//
//	"{R}, Sacrifice this creature: Target black creature gets +1/+0 and gains
//	 first strike until end of turn."
//
// Ridged Kusite's pump-and-first-strike body on a black target.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ff052137-2ffd-4399-8fdd-906f8e2041f8",
		Name:         "Enslaved Dwarf",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{R}, Sacrifice this creature: Target black creature gets +1/+0 and gains first strike until end of turn.",
			Purpose: effects.ForTargets(effects.BenefitUntilEOT(0, 1, 0, "first strike")),
			Cost:    effects.Plus(effects.ManaCost("{R}"), effects.SacrificeThis()),
			Targets: effects.TargetCreature("target black creature", effects.OfColor("B")),
			Effect:  effects.PumpAndGrantFirstTarget(1, 0, "Enslaved Dwarf — +1/+0 and first strike until end of turn", "first strike"),
		}},
	})
}
