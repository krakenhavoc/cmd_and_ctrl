package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Decisions, Decisions — Sorcery {3}{U} (Unfinity, #6479 f158):
//
//	"Reveal the top three cards of your library, then choose a consonant. (Y
//	 counts.) Put each card that has the chosen letter in the first word of
//	 its name from among them into your hand and the rest on the bottom of
//	 your library in any order."
//
// The reveal comes first and the consonant is a keyed option pick of the
// twenty-one (Y included), so a table waiting on it is a restore point. A
// card matches if its first word holds the letter anywhere, in either case.
// A library of fewer than three cards reveals what it has.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "378b29c5-9f63-420c-87f5-627f9fae2663",
		Name:         "Decisions, Decisions",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 1, Answers: game.AnswerValue},
		OnResolve:    effects.F158DecisionsDecisions,
	})
}
