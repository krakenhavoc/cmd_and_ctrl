package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Gate to the Citadel — Land — Plains Gate (Historic Horizons, S82 GAP7 batch f104,
// #6479):
//
//	"({T}: Add {W}.)
//	 Gate to the Citadel enters the battlefield tapped.
//	 {3}{W}, {T}: Seek a nonland card. Activate only once."
//
// The Gate cycle's shared entry (S82F104SeekGate); seek is the S7-03 seam
// (seek.go).
//
// No simplification.
func init() {
	effects.Register(effects.S82F104SeekGate("ee6fe023-5917-4055-b379-0d3958b40ce7", "Gate to the Citadel", "W"))
}
