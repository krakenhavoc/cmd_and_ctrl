package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Masako the Humorless — Legendary Creature — Human Advisor {2}{W}, 2/1
// (Betrayers of Kamigawa, #5603):
//
//	"Flash
//	Tapped creatures you control can block as though they were untapped."
//
// Flash is the printed keyword. The static is BlockRule.TappedCanBlock: while
// Masako is on the battlefield, every tapped creature its controller controls
// is eligible to block (CR 509.1a), so the block options, the block-decision
// signal and the CR 509.1c requirement search all count it. Blocking does not
// untap it.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "bb9e77c0-eb94-4bba-9b71-1935be280b75",
		Name:            "Masako the Humorless",
		Purpose:         game.Purpose{Answers: game.AnswerMakesBlocker},
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash"},
		BlockRules:      []game.BlockRule{{TappedCanBlock: true}},
	})
}
