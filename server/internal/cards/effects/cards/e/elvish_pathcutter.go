package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Elvish Pathcutter — Creature — Elf Scout {3}{G}, 1/2 (Onslaught):
//
//	"{2}{G}: Target Elf creature gains forestwalk until end of turn."
//
// Weatherseed Elf's grant with an Elf-only clause.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0bb860c5-41af-494e-9b0f-d05d6fa8255c",
		Name:         "Elvish Pathcutter",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}{G}: Target Elf creature gains forestwalk until end of turn.",
			Purpose: effects.ForTargets(effects.BenefitUntilEOT(0, 0, 0, "forestwalk")),
			Cost:    effects.ManaCost("{2}{G}"),
			Targets: effects.TargetCreature("target Elf creature", effects.OfCreatureType("Elf")),
			Effect:  effects.NeoB07TargetGetsUntilEOT("Elvish Pathcutter — forestwalk until end of turn", 0, 0, "forestwalk"),
		}},
	})
}
