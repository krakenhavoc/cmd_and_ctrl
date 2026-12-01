package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Nantuko Disciple — Creature — Insect Druid {3}{G} 2/2 (Eighth Edition, #5607):
//
//	"{G}, {T}: Target creature gets +2/+2 until end of turn."
//
// Any creature, its own included; the pump is locked on the object chosen
// (CR 611.2c) and does nothing if that creature is gone as the ability
// resolves (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "230be0f8-03a4-4452-84c1-ea14cfe49737",
		Name:         "Nantuko Disciple",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{G}, {T}: Target creature gets +2/+2 until end of turn.",
			Purpose: effects.ForTargets(effects.BenefitUntilEOT(0, 2, 2)),
			Cost:    effects.Plus(effects.ManaCost("{G}"), effects.TapCost()),
			Targets: effects.TargetCreature("target creature"),
			Effect:  effects.BoostTargetUntilEOT("Nantuko Disciple — +2/+2", 2, 2),
		}},
	})
}
