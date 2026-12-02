package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ronin Houndmaster — Creature — Human Samurai {2}{R}, 2/2 (Champions of Kamigawa,
// S82 OLD gap batch d116, #5603):
//
//	"Haste
//	 Bushido 1"
//
// Haste is printed; Bushido 1 is the shared keyword trigger (CR 702.45a).
//
// No simplification.
func init() {
	effects.ChkB1Bushido("69a3de91-bb18-4e37-975e-0f4becafa34f", "Ronin Houndmaster", 1, "haste")
}
