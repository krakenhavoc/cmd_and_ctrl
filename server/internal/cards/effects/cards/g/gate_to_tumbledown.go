package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Gate to Tumbledown — Land — Mountain Gate (Historic Horizons, S82 GAP7 batch f104,
// #6479):
//
//	"({T}: Add {R}.)
//	 Gate to Tumbledown enters the battlefield tapped.
//	 {3}{R}, {T}: Seek a nonland card. Activate only once."
//
// The Gate cycle's shared entry (S82F104SeekGate); seek is the S7-03 seam
// (seek.go).
//
// No simplification.
func init() {
	effects.Register(effects.S82F104SeekGate("d95a2bc0-011a-4506-88ce-d950585f44e2", "Gate to Tumbledown", "R"))
}
