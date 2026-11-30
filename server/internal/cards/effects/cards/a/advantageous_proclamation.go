package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Advantageous Proclamation — Conspiracy (Conspiracy, #5557):
//
//	"(Start the game with this conspiracy face up in the command zone.)
//	 Your minimum deck size is reduced by five."
//
// A deck-construction rule, checked where every deck rule is: the lobby's deck
// checker reads it off the conspiracy in the submitted deck's sideboard
// (internal/deck, ADR 0227's 2026-11-30 amendment) and lowers the minimum by
// five for each copy (CR 100.2a's 60, or CR 903.5a's 100 in Commander, whose
// maximum stays 100). In the game it does nothing more.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "86373537-7424-416a-8d89-cc38f6538458",
		Name:         "Advantageous Proclamation",
		Completeness: effects.CompletenessFull,
	})
}
