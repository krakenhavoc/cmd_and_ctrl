package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Forest — Basic Land — Forest (conjured by Argothian Uprooting and Gilt-Leaf
// Alchemist, #6479):
//
//	"({T}: Add {G}.)"
//
// A basic land type carries its own intrinsic mana ability (CR 305.6), so the
// entry declares nothing: it exists so a conjured Forest is a catalog card like
// every other conjured name (TestEveryConjurableIsACatalogCard).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b34bb2dc-c1af-4d77-b0b3-a0fb342a5fc6",
		Name:         "Forest",
		Completeness: effects.CompletenessFull,
	})
}
