package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Burn the Phyresis — Enchantment {2}{R} (Unknown Event, S82 gap7 f053,
// #6479):
//
//	"Poison Tolerance +2 (It takes two additional poison counters for you
//	 to lose the game to poison.)
//	 When Burn the Phyresis enters the battlefield, it deals 3 damage to any
//	 target."
//
// Poison Tolerance is Spec.PoisonTolerance (game/poison_tolerance.go).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "24c90595-e5e9-4e27-acd0-661b27afad88",
		Name:            "Burn the Phyresis",
		Completeness:    effects.CompletenessFull,
		PoisonTolerance: 2,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisEnters("Burn the Phyresis — 3 damage to any target", effects.DamageToFirstTarget(3)), effects.TargetAny()),
		},
	})
}
