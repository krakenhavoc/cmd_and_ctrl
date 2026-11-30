package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Seafarer's Quay — Land (Legends, S82 OLD batch 881, #5639):
//
//	"Blue legendary creatures you control have "bands with other legendary
//	 creatures.""
//
// A layer-6 grant of the bands-with-other token (CR 702.22c) to the
// controller's legendary creatures of that colour, through the shared
// effects.OldB881BandsLandSpec.
//
// No simplification.
func init() {
	effects.Register(effects.OldB881BandsLandSpec("f71f01bc-caae-426b-a25a-bfbfeb9feb67", "Seafarer's Quay", "U"))
}
