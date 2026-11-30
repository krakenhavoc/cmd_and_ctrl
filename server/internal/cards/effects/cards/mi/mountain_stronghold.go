package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Mountain Stronghold — Land (Legends, S82 OLD batch 881, #5639):
//
//	"Red legendary creatures you control have "bands with other legendary
//	 creatures.""
//
// A layer-6 grant of the bands-with-other token (CR 702.22c) to the
// controller's legendary creatures of that colour, through the shared
// effects.OldB881BandsLandSpec.
//
// No simplification.
func init() {
	effects.Register(effects.OldB881BandsLandSpec("af147bb6-aa46-4fc9-af96-de3740c19fd5", "Mountain Stronghold", "R"))
}
