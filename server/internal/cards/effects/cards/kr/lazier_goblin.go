package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lazier Goblin — Creature — Goblin {R}, 2/1 (Mystery Booster 2 playtest,
// S8-31, #6479):
//
//	"Motivate {3}{R} (This creature can't attack or block unless you have
//	 paid its motivate cost once. Motivate only as a sorcery.)
//	 When Lazier Goblin enters, it deals 2 damage to any target."
//
// Motivate is effects.Seam831Motivate: a sorcery-speed activated ability
// whose paid cost is recorded for this object and its activating player,
// read live by the attack restriction and the block rule.
//
// No simplification.
func init() {
	motivate, attack, block := effects.Seam831Motivate("{3}{R}")
	effects.Register(effects.Spec{
		OracleID:     "a1ac2c7b-f2cc-46dc-91e8-411e989473eb",
		Name:         "Lazier Goblin",
		Completeness: effects.CompletenessFull,
		Activated:    []effects.ActivatedAbility{motivate},
		Static:       []game.StaticAbility{attack},
		BlockRules:   []game.BlockRule{block},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.Targeting(effects.WhenThisEnters("Lazier Goblin — 2 damage to any target",
				effects.SourceDealsDamageToEachLegalTarget(2)), effects.TargetAny()), effects.ForTargets(effects.DamageToTarget(0, 2))),
		},
	})
}
