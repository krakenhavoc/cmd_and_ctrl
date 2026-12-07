package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Island — Basic Land — Island (#6479):
//
//	"({T}: Add {U}.)"
//
// A basic land type carries its own intrinsic mana ability (CR 305.6), so the
// entry declares nothing: it exists so a Island is a catalog card like every
// other basic, as cards/fl/forest.go registers Forest.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b2c6aa39-2d2a-459c-a555-fb48ba993373",
		Name:         "Island",
		Completeness: effects.CompletenessFull,
	})
}
