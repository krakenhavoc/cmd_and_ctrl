package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sidar Kondo — Vanguard (Vanguard, hand -1, life +12):
//
//	"{3}: Target creature gets +3/+3 until end of turn."
//
// A vanguard card in its owner's command zone (CR 902.7, ADR 0232).
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3aac9724-241f-4a54-806c-a6d3e8cf24ea",
		Name:         "Sidar Kondo",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}: Target creature gets +3/+3 until end of turn.",
			Zones:   effects.VanguardZone,
			Purpose: effects.ForTargets(effects.BenefitUntilEOT(0, 3, 3)),
			Cost:    effects.ManaCost("{3}"),
			Targets: effects.TargetCreature("target creature"),
			Effect:  effects.BoostTargetUntilEOT("Sidar Kondo — +3/+3 until end of turn", 3, 3),
		}},
	})
}
