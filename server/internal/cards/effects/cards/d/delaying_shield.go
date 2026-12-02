package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Delaying Shield — Enchantment {3}{W} (Odyssey, S82 gap batch d012, #5613):
//
//	"If damage would be dealt to you, put that many delay counters on this
//	 enchantment instead.
//	 At the beginning of your upkeep, remove all delay counters from this
//	 enchantment. For each delay counter removed this way, you lose 1 life unless
//	 you pay {1}{W}."
//
// Force Bubble's replacement with delay counters (CR 614.1a): the damage is
// never dealt. The upkeep clause removes every counter, then asks the {1}{W}
// payment once per counter removed, in turn; each unpaid one costs 1 life.
//
// No simplification.
func init() {
	effects.OldD012RegisterDelayingShield()
	effects.Register(effects.Spec{
		OracleID:     "e03b553a-3d0d-453e-ad3e-f7d4b9fb2624",
		Name:         "Delaying Shield",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.OldD012DelayingShieldReplacement()},
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Delaying Shield — remove all delay counters; lose 1 life for each unless you pay {1}{W}", effects.OldD012DelayingShieldUpkeep),
		},
	})
}
