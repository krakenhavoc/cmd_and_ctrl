package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Soulsworn Jury — Creature — Spirit {2}{W}, 1/4 (Dissension, S82 gap batch
// d075, #5598):
//
//	"Defender (This creature can't attack.)
//	 {1}{U}, Sacrifice this creature: Counter target creature spell."
//
// Brine Shaman's counter with the Jury as its own sacrifice cost, paid as the
// ability is activated; the target is a creature spell on the stack, judged as
// it is chosen and again as the ability resolves (CR 608.2b), and a spell that
// can't be countered stays.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "06424141-2c26-4ee8-83c2-dac62e3d3540",
		Name:            "Soulsworn Jury",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"defender"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{U}, Sacrifice this creature: Counter target creature spell.",
			Purpose: effects.ForTargets(effects.CountersTarget(0)),
			Cost:    effects.Plus(effects.ManaCost("{1}{U}"), effects.SacrificeThis()),
			Targets: effects.TargetSpell("target creature spell", effects.Creature()),
			Effect:  effects.CounterTheChosenSpell,
		}},
	})
}
