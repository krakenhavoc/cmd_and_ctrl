package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Daru Lancer — Creature — Human Soldier {4}{W}{W}, 3/4 (Onslaught, #5610):
//
//	"First strike
//	 Morph {2}{W}{W}"
//
// First strike is a printed keyword; morph is the shared constructor: the
// face-down cast for {3} and the {2}{W}{W} turn-up.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "21edfe1a-2c53-44b3-b0d1-3dba8fb3346d",
		Name:             "Daru Lancer",
		Completeness:     effects.CompletenessFull,
		PrintedKeywords:  []string{"first strike"},
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{2}{W}{W}")},
	})
}
