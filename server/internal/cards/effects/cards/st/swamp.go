package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Swamp — Basic Land — Swamp (#6479):
//
//	"({T}: Add {B}.)"
//
// A basic land type carries its own intrinsic mana ability (CR 305.6), so the
// entry declares nothing: it exists so a Swamp is a catalog card like every
// other basic, as cards/fl/forest.go registers Forest.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "56719f6a-1a6c-4c0a-8d21-18f7d7350b68",
		Name:         "Swamp",
		Completeness: effects.CompletenessFull,
	})
}
