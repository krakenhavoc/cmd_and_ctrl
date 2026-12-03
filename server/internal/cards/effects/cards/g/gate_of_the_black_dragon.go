package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Gate of the Black Dragon — Land — Swamp Gate (Historic Horizons, S82 GAP7 batch f104,
// #6479):
//
//	"({T}: Add {B}.)
//	 Gate of the Black Dragon enters the battlefield tapped.
//	 {3}{B}, {T}: Seek a nonland card. Activate only once."
//
// The Gate cycle's shared entry (S82F104SeekGate); seek is the S7-03 seam
// (seek.go).
//
// No simplification.
func init() {
	effects.Register(effects.S82F104SeekGate("0c4f9284-8b68-46c1-913c-9bd5b2653d06", "Gate of the Black Dragon", "B"))
}
