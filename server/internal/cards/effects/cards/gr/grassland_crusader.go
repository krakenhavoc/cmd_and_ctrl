package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Grassland Crusader — Creature — Human Cleric Soldier {5}{W}, 2/4
// (Onslaught):
//
//	"{T}: Target Elf or Soldier creature gets +2/+2 until end of turn."
//
// Daru Encampment's pump with an either-type clause; the Crusader is a
// Soldier itself and may target itself.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b4cff81a-0c60-417d-acf9-2170ebdbea14",
		Name:         "Grassland Crusader",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Target Elf or Soldier creature gets +2/+2 until end of turn.",
			Purpose: effects.ForTargets(effects.BenefitUntilEOT(0, 2, 2)),
			Cost:    effects.TapCost(),
			Targets: effects.TargetCreature("target Elf or Soldier creature", effects.Or(effects.OfCreatureType("Elf"), effects.OfCreatureType("Soldier"))),
			Effect:  effects.BoostTargetUntilEOT("Grassland Crusader — +2/+2 until end of turn", 2, 2),
		}},
	})
}
