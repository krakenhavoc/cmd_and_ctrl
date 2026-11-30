package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ghosts of the Damned — Creature — Spirit {1}{B}{B}, 0/2 (Legends, S82 OLD batch 871):
//
//	"{T}: Target creature gets -1/-0 until end of turn."
//
// A tap ability with a target chosen as it is activated; a target that is gone
// or no longer a creature by resolution is illegal and nothing happens
// (CR 608.2b). The {T} obeys summoning sickness (CR 302.6).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1b3bbd3c-f5ef-4940-82a2-d36f4d148b9a",
		Name:         "Ghosts of the Damned",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Target creature gets -1/-0 until end of turn.",
			Purpose: effects.ForTargets(effects.HarmUntilEOT(0, -1, 0)),
			Cost:    effects.TapCost(),
			Targets: effects.TargetCreature("target creature"),
			Effect:  effects.BoostTargetUntilEOT("Ghosts of the Damned — -1/-0 until end of turn", -1, 0),
		}},
	})
}
