package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Chains of Mephistopheles — Enchantment {1}{B} (Legends, #5639):
//
//	"If a player would draw a card except the first one they draw in each
//	 of their draw steps, that player discards a card instead. If the player
//	 discards a card this way, they draw a card. If the player doesn't
//	 discard a card this way, they mill a card."
//
// effects.ChainsDrawReplacement (chains_draw_replacement.go), shared with
// Magus of the Chains, which prints the same text on a creature.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "eae87919-6322-4bd2-ae9c-b1ce25d686da",
		Name:         "Chains of Mephistopheles",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.ChainsDrawReplacement("Chains of Mephistopheles")},
	})
}
