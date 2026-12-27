package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Hydromorph Gull — Creature — Elemental Bird {3}{U}{U}, 3/3 (Torment, S82 gap
// d003, #5612):
//
//	"Flying
//	 {U}, Sacrifice this creature: Counter target spell that targets a creature you
//	 control."
//
// Hydromorph Guardian's ability on a flier.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "124fea1b-c0e9-4e56-b026-82dddee0d36e",
		Name:            "Hydromorph Gull",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{U}, Sacrifice this creature: Counter target spell that targets a creature you control.",
			Purpose: effects.ForTargets(effects.CountersTarget(0)),
			Cost:    effects.Plus(effects.ManaCost("{U}"), effects.SacrificeThis()),
			Targets: effects.TargetSpell("target spell that targets a creature you control", effects.S82OldD003SpellTargetsACreatureYouControl),
			Effect:  effects.CounterTheChosenSpell,
		}},
	})
}
