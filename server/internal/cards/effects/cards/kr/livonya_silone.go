package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Livonya Silone — Legendary Creature — Human Warrior {2}{R}{R}{G}{G}, 4/4 (Legends, S82 OLD
// batch 875, #5639):
//
//	"First strike; legendary landwalk (This creature can't be blocked as long as
//	 defending player controls a legendary land.)"
//
// Ayumi, the Last Visitor's engine keyword (CR 702.14c, game/landwalk.go) beside
// first strike.
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "57f2aa02-f5f3-42a5-939d-5cc94200951e",
		Name:            "Livonya Silone",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"first strike", "legendary landwalk"},
	})
}
