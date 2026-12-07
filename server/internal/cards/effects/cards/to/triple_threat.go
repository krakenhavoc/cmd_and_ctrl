package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Triple Threat — Enchantment {2}{R} (Unknown Event playtest, S82 GAP8
// batch g030, seam S8-15, #6479):
//
//	"If an opponent would be dealt commander damage, they receive triple
//	 that amount of commander damage instead. (They don't actually take
//	 more damage, it just counts as triple the amount of commander
//	 damage.)"
//
// Commander damage is the CR 903.10a tally of combat damage a commander
// deals a player. The damage is dealt as usual (the life lost, lifelink,
// "is dealt damage" triggers all see the real amount); only what an
// opponent of Triple Threat's controller adds to that commander's tally
// is tripled (Spec.OpponentCommanderDamageMultiplier, read where the
// tally is written, game/commander_followups.go). Two Triple Threats
// controlled by opponents of the player multiply in turn (nine times).
// While Triple Threat has lost its abilities it multiplies nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:                          "bdcdbbf2-f8a0-42ec-841c-0dcc84c95bc4",
		Name:                              "Triple Threat",
		Completeness:                      effects.CompletenessFull,
		OpponentCommanderDamageMultiplier: 3,
	})
}
