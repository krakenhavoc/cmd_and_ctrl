package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Adventurers' Guildhouse — Land (Legends, S82 OLD batch 881, #5639):
//
//	"Green legendary creatures you control have "bands with other legendary
//	 creatures.""
//
// A layer-6 grant of the bands-with-other token (CR 702.22c) to the
// controller's legendary creatures of that colour, through the shared
// effects.OldB881BandsLandSpec.
//
// No simplification.
func init() {
	effects.Register(effects.OldB881BandsLandSpec("bf29b215-d4f5-4641-97ef-b65d4c463e72", "Adventurers' Guildhouse", "G"))
}
