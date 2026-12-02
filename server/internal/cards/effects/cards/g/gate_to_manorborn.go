package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Gate to Manorborn — Land — Forest Gate (Historic Horizons, S82 GAP7 batch f104,
// #6479):
//
//	"({T}: Add {G}.)
//	 Gate to Manorborn enters the battlefield tapped.
//	 {3}{G}, {T}: Seek a nonland card. Activate only once."
//
// The Gate cycle's shared entry (S82F104SeekGate); seek is the S7-03 seam
// (seek.go).
//
// No simplification.
func init() {
	effects.Register(effects.S82F104SeekGate("eb64ece7-e75f-4812-89cc-9522beb5219e", "Gate to Manorborn", "G"))
}
