package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Plains — Basic Land — Plains (conjured by Norn's Fetchling, #6479):
//
//	"({T}: Add {W}.)"
//
// A basic land type carries its own intrinsic mana ability (CR 305.6), so the
// entry declares nothing: it exists so a conjured Plains is a catalog card like
// every other conjured name (TestEveryConjurableIsACatalogCard).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "bc71ebf6-2056-41f7-be35-b2e5c34afa99",
		Name:         "Plains",
		Completeness: effects.CompletenessFull,
	})
}
