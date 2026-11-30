package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Hatchet Bully — Creature — Goblin Warrior {3}{R}, 3/3 (Eventide, #5590):
//
//	"{2}{R}, {T}, Put a -1/-1 counter on a creature you control: This
//	 creature deals 2 damage to any target."
//
// "Put a -1/-1 counter on a creature you control" as a cost is exactly
// blight 1 (CR 701.68a): the activator names any creature they control, the
// Bully included, as they activate, and with none the ability can't be
// activated (CR 701.68b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "860affd6-8f48-4630-b613-d147299b0355",
		Name:         "Hatchet Bully",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}{R}, {T}, Put a -1/-1 counter on a creature you control: This creature deals 2 damage to any target.",
			Cost:    effects.Plus(effects.ManaCost("{2}{R}"), effects.TapCost(), effects.BlightN(1)),
			Targets: effects.TargetAny(),
			Purpose: effects.ForTargets(effects.DamageToTarget(0, 2)),
			Effect:  effects.SourceDealsDamageToEachLegalTarget(2),
		}},
	})
}
