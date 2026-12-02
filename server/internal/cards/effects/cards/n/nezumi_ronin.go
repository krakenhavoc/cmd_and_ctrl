package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Nezumi Ronin — Creature — Rat Samurai {2}{B}, 3/1 (Champions of Kamigawa, S82
// OLD gap batch d114, #5603):
//
//	"Bushido 1"
//
// The shared keyword trigger (CR 702.45a).
//
// No simplification.
func init() {
	effects.ChkB1Bushido("0f9672ac-f4fc-46e8-9fe5-93b3e66810a4", "Nezumi Ronin", 1)
}
