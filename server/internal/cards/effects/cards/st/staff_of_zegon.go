package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Staff of Zegon — Artifact {4} (Antiquities, S82 OLD b887, #5640):
//
//	"{3}, {T}: Target creature gets -2/-0 until end of turn."
//
// A target that is gone takes the ability with it (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "52c53132-146a-4912-8e0f-1d4d9937fff3",
		Name:         "Staff of Zegon",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}, {T}: Target creature gets -2/-0 until end of turn.",
			Cost:    effects.Plus(effects.ManaCost("{3}"), effects.TapCost()),
			Purpose: effects.ForTargets(effects.HarmUntilEOT(0, -2, 0)),
			Targets: effects.TargetCreature("target creature"),
			Effect:  effects.OldB887TargetGetsMinusTwoZero,
		}},
	})
}
