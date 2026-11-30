package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Flash Flood — Instant {U} (Legends, S82 OLD batch 876, #5639):
//
//	"Choose one —
//	 • Destroy target red permanent.
//	 • Return target Mountain to its owner's hand."
//
// Active Volcano's shape in the other colors (OldB876ColorAndLandHoser).
// No simplification.
func init() {
	effects.Register(effects.OldB876ColorAndLandHoser("c2b5d847-f52a-43e3-a5d2-d53cae3d8936", "Flash Flood", "R", "red", "Mountain"))
}
