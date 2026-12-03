package cardsu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Uthgardt Fury — Enchantment {1}{R}{R} (Baldur's Gate Heroes, Alchemy):
//
//	"When Uthgardt Fury enters the battlefield, it deals 4 damage to any
//	 target.
//	 Damage isn't removed from creatures your opponents control during
//	 cleanup steps."
//
// The static is Spec.OpponentCreaturesKeepDamage (game/cleanup_damage.go):
// the CR 514.2 sweep skips every creature whose controller is not the Fury's
// controller while the Fury is on the battlefield and has its abilities. The
// kept damage is ordinary marked damage, so it counts toward lethal on later
// turns, and regeneration or leaving the battlefield still clears it. The
// trigger is an ordinary enters-the-battlefield one: the Fury deals the damage
// (it is the source even if it has left, CR 608.2h).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:                    "b859b50c-8a72-4cb9-be56-cc5153e3c1a1",
		Name:                        "Uthgardt Fury",
		Completeness:                effects.CompletenessFull,
		OpponentCreaturesKeepDamage: true,
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.Targeting(effects.WhenThisEnters("Uthgardt Fury — 4 damage to any target", effects.SourceDealsDamageToEachLegalTarget(4)),
				effects.TargetAny()), effects.ForTargets(effects.DamageToTarget(0, 4))),
		},
	})
}
