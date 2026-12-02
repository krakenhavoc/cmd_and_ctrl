package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Mothrider Samurai — Creature — Human Samurai {3}{W}, 2/2 (Champions of
// Kamigawa, S82 OLD gap batch d113, #5603):
//
//	"Flying
//	 Bushido 1"
//
// Flying is printed; Bushido 1 is the shared keyword trigger (CR 702.45a).
//
// No simplification.
func init() {
	effects.ChkB1Bushido("38530399-d2c9-4445-92ba-14c5cd438055", "Mothrider Samurai", 1, "flying")
}
