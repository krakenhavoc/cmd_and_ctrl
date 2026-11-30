package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Pradesh Gypsies — Creature — Human Nomad {2}{G}, 1/1 (Legends, S82 OLD batch 871):
//
//	"{1}{G}, {T}: Target creature gets -2/-0 until end of turn."
//
// Ghosts of the Damned's shrink with a mana cost beside the tap and -2/-0.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "37c49483-bef6-47c6-9354-ead8560d48da",
		Name:         "Pradesh Gypsies",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{G}, {T}: Target creature gets -2/-0 until end of turn.",
			Purpose: effects.ForTargets(effects.HarmUntilEOT(0, -2, 0)),
			Cost:    effects.Plus(effects.ManaCost("{1}{G}"), effects.TapCost()),
			Targets: effects.TargetCreature("target creature"),
			Effect:  effects.BoostTargetUntilEOT("Pradesh Gypsies — -2/-0 until end of turn", -2, 0),
		}},
	})
}
