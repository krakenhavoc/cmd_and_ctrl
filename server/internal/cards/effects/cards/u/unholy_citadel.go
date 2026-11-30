package cardsu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Unholy Citadel — Land (Legends, S82 OLD batch 881, #5639):
//
//	"Black legendary creatures you control have "bands with other legendary
//	 creatures.""
//
// A layer-6 grant of the bands-with-other token (CR 702.22c) to the
// controller's legendary creatures of that colour, through the shared
// effects.OldB881BandsLandSpec.
//
// No simplification.
func init() {
	effects.Register(effects.OldB881BandsLandSpec("d410027b-1c22-461e-939d-06a2c851352e", "Unholy Citadel", "B"))
}
