package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ring of Immortals — Artifact {5} (Legends, S82 OLD batch 883, #5639):
//
//	"{3}, {T}: Counter target instant or Aura spell that targets a permanent
//	 you control."
//
// Avoid Fate's counter on an ability: the spell must be an instant or an Aura
// that targets a permanent the Ring's controller controls, as it is announced
// and again as it resolves (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "468a8c2e-0cc2-4108-809d-42ca1eb25ff2",
		Name:         "Ring of Immortals",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}, {T}: Counter target instant or Aura spell that targets a permanent you control.",
			Purpose: effects.ForTargets(effects.CountersTarget(0)),
			Cost:    effects.Plus(effects.ManaCost("{3}"), effects.TapCost()),
			Targets: effects.TargetSpell("target instant or Aura spell that targets a permanent you control", effects.OldB883InstantOrAuraSpellTargetingYourPermanent()),
			Effect:  effects.CounterTheChosenSpell,
		}},
	})
}
