package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Active Volcano — Instant {R} (Legends, S82 OLD batch 876, #5639):
//
//	"Choose one —
//	 • Destroy target blue permanent.
//	 • Return target Island to its owner's hand."
//
// Two bullets, each with its own target (OldB876ColorAndLandHoser). The Island is any land
// with the subtype, basic or not.
// No simplification.
func init() {
	effects.Register(effects.OldB876ColorAndLandHoser("205ffa76-ff8e-4405-b21a-42358a9883c2", "Active Volcano", "U", "blue", "Island"))
}
