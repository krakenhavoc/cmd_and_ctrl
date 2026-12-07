package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Mountain — Basic Land — Mountain (#6479):
//
//	"({T}: Add {R}.)"
//
// A basic land type carries its own intrinsic mana ability (CR 305.6), so the
// entry declares nothing: it exists so a Mountain is a catalog card like every
// other basic, as cards/fl/forest.go registers Forest.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a3fb7228-e76b-4e96-a40e-20b5fed75685",
		Name:         "Mountain",
		Completeness: effects.CompletenessFull,
	})
}
