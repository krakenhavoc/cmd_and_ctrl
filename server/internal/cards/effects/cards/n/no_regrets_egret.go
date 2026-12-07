package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// No-Regrets Egret — Creature — Bird Scout {1}{U}, 2/2 (Mystery Booster 2
// playtest card; S82 GAP9 S9-13, batch h023, #6479):
//
//	"Flying
//	 Any time you could mulligan and No-Regrets Egret is in your hand, you
//	 may reveal No-Regrets Egret. If you do, look at the top two cards of
//	 your library. (Put those cards back in the same order. You can still
//	 mulligan.)"
//
// The second paragraph is a further answer in the mulligan window, on
// Serum Powder's shape (MulliganRevealLookTop, game/mulligan_look_top.go):
// offered to the seat whose turn it is to keep or mulligan while this card
// is in its hand. The card is revealed to the table, the seat looks at the
// top two cards of its library (nothing moves, so they stay in the same
// order), and it decides again. It is not a mulligan.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:              "9ee38cb1-6a7f-42b7-814b-3c633f6762ac",
		Name:                  "No-Regrets Egret",
		Completeness:          effects.CompletenessFull,
		PrintedKeywords:       []string{"flying"},
		MulliganRevealLookTop: 2,
	})
}
