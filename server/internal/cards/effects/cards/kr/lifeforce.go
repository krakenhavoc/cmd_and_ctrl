package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Lifeforce — Enchantment {G}{G} (Limited Edition Alpha, S82 OLD batch 906, #5642):
//
//	"{G}{G}: Counter target black spell."
//
// Douse's counter for a black spell and any player may not use it: only the
// enchantment's controller activates it. The colour is judged at activation
// and again as the ability resolves (CR 608.2b), so a spell that stopped
// being black is not countered; a spell is black through the layers.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "07ae1fe5-5c3e-4d94-b809-8defd2ef44e3",
		Name:         "Lifeforce",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{G}{G}: Counter target black spell.",
			Purpose: effects.ForTargets(effects.CountersTarget(0)),
			Cost:    effects.ManaCost("{G}{G}"),
			Targets: effects.TargetSpell("target black spell", effects.OfColor("B")),
			Effect:  effects.CounterTheChosenSpell,
		}},
	})
}
