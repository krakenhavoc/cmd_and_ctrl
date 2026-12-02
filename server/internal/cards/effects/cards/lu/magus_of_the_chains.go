package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Magus of the Chains — Creature — Human Wizard {1}{B}, 2/2 (Mystery
// Booster 2 playtest):
//
//	"If a player would draw a card except the first one they draw in each
//	 of their draw steps, that player discards a card instead. If the player
//	 discards a card this way, they draw a card. If the player doesn't
//	 discard a card this way, they mill a card."
//
// Chains of Mephistopheles' text on a creature: the same draw replacement,
// effects.ChainsDrawReplacement. The draw a discard buys is the modified
// event (CR 614.5), so this replacement doesn't apply to it again and it
// does not recurse; another Chains or Magus still may.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "401c5a8a-25f7-493a-b8d7-8679dd6949d6",
		Name:         "Magus of the Chains",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.ChainsDrawReplacement("Magus of the Chains")},
	})
}
