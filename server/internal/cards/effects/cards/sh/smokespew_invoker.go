package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Smokespew Invoker — Creature — Zombie Mutant {2}{B}, 3/1 (Legions, S82 OLD gap
// batch d036, #5609):
//
//	"{7}{B}: Target creature gets -3/-3 until end of turn."
//
// Any creature, the Invoker included; a target that has left is skipped on
// resolution (CR 608.2b).
//
// No simplification.
func init() {
	const label = "Smokespew Invoker — target creature gets -3/-3 until end of turn"
	effects.Register(effects.Spec{
		OracleID:     "a6df9679-1e4c-4791-855b-28bc2fa35b49",
		Name:         "Smokespew Invoker",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{7}{B}: Target creature gets -3/-3 until end of turn.",
			Purpose: effects.ForTargets(effects.HarmUntilEOT(0, -3, -3)),
			Cost:    effects.ManaCost("{7}{B}"),
			Targets: effects.TargetCreature("target creature"),
			Effect:  effects.BoostTargetUntilEOT(label, -3, -3),
		}},
	})
}
