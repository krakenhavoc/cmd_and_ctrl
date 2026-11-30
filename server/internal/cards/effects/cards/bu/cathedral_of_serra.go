package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Cathedral of Serra — Land (Legends, S82 OLD batch 881, #5639):
//
//	"White legendary creatures you control have "bands with other legendary
//	 creatures.""
//
// A layer-6 grant of the bands-with-other token (CR 702.22c) to the
// controller's legendary creatures of that colour, through the shared
// effects.OldB881BandsLandSpec.
//
// No simplification.
func init() {
	effects.Register(effects.OldB881BandsLandSpec("4b9922b9-c5b5-467e-8a5b-1e45e862194d", "Cathedral of Serra", "W"))
}
