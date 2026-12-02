package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Gate to Seatower — Land — Island Gate (Historic Horizons, S82 GAP7 batch f104,
// #6479):
//
//	"({T}: Add {U}.)
//	 Gate to Seatower enters the battlefield tapped.
//	 {3}{U}, {T}: Seek a nonland card. Activate only once."
//
// The Gate cycle's shared entry (S82F104SeekGate); seek is the S7-03 seam
// (seek.go).
//
// No simplification.
func init() {
	effects.Register(effects.S82F104SeekGate("357132e0-1d8d-4d2d-a73d-b3e0f4196310", "Gate to Seatower", "U"))
}
