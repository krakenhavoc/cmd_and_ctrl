package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Hammerfest Boomtacular — Enchantment {3}{R}{R} (Unstable, S82 gap7 f168,
// #6479):
//
//	"Whenever you cast a spell with a Goblin Explosioneers watermark, this
//	 enchantment deals 2 damage to any target."
//
// The watermark is a fact of the spell's printing (game.PrintedFacts.Watermark
// "goblinexplosioneers", S7-10), read as the spell is cast; a copy of a spell
// is not cast, and a spell with no printing has no watermark. The target is
// chosen as the trigger goes on the stack (CR 603.3d) and the damage is dealt
// by the enchantment, last known if it has gone (CR 608.2h).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "327c96dc-c7a6-4c32-b9cb-5ed11f5c932f",
		Name:         "Hammerfest Boomtacular",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.Targeting(effects.WheneverYouCast(effects.WithWatermark("goblinexplosioneers"),
				"Hammerfest Boomtacular — this enchantment deals 2 damage to any target",
				effects.SourceDealsDamageToEachLegalTarget(2)), effects.TargetAny()),
				effects.ForTargets(effects.DamageToTarget(0, 2))),
		},
	})
}
