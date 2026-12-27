package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Hydromorph Guardian — Creature — Elemental {2}{U}, 2/2 (Torment, S82 gap d003,
// #5612):
//
//	"{U}, Sacrifice this creature: Counter target spell that targets a creature you
//	 control."
//
// Mistfolk's activated counter, aimed at a spell on the stack with a target that is
// a creature the activator controls (Keep Safe's clause for creatures). If the
// spell is gone as the ability resolves, nothing happens (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c426c2b0-82fa-4ea0-bbdb-3a40e60c495e",
		Name:         "Hydromorph Guardian",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{U}, Sacrifice this creature: Counter target spell that targets a creature you control.",
			Purpose: effects.ForTargets(effects.CountersTarget(0)),
			Cost:    effects.Plus(effects.ManaCost("{U}"), effects.SacrificeThis()),
			Targets: effects.TargetSpell("target spell that targets a creature you control", effects.S82OldD003SpellTargetsACreatureYouControl),
			Effect:  effects.CounterTheChosenSpell,
		}},
	})
}
