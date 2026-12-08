package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Pokey, the Scallywagg — {U}{R} Legendary Creature — Brushwagg Pirate 2/2
// (Mystery Booster 2, S82 seam S10-07, #6479, gap10 batch j008):
//
//	"Menace
//	 If you would flip a coin, you may instead roll a d20. 1−10 is tails
//	 and 11−20 is heads. (It counts as rolling a die, not flipping a coin.)
//	 If you would roll a d20, you may instead flip a coin. Tails is 1 and
//	 heads is 20. (It counts as flipping a coin, not rolling a die.)"
//
// Two coin-flip rules (game/coin_flip_rules.go), read off the battlefield
// whenever its controller flips or rolls. Each coin is asked about in turn
// (game/coin_flip_door.go): a d20 in its place goes through the dice door,
// so it is announced as a die and can be rerolled or modified, and its
// result decides the face (a called coin is won when the face is the call).
// Before a roll of d20s is drawn, its controller chooses how many of them a
// coin stands in for: each is an uncalled coin announced as a flip (so
// "whenever you win a coin flip" and Krark's Thumb see it), never as a die,
// and its 1 or 20 is the die's result. A d20 that stood in for a coin is not
// asked about again, nor a coin that stood in for a d20 (CR 614.5).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "146fe477-129f-42af-825d-6e524089fd5a",
		Name:            "Pokey, the Scallywagg",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"menace"},
		CoinFlipRules: []game.CoinFlipRule{
			{Label: "Pokey, the Scallywagg — roll a d20 instead", CoinToD20: true},
			{Label: "Pokey, the Scallywagg — flip a coin instead", D20ToCoin: true},
		},
	})
}
