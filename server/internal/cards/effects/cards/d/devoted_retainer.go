package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Devoted Retainer — Creature — Human Samurai {W}, 1/1 (Champions of
// Kamigawa, S82 #5603):
//
//	"Bushido 1"
//
// The shared keyword body (the other plain bushido creatures use it).
//
// No simplification.
func init() {
	effects.ChkB1Bushido("54970935-b3d3-4f65-a262-c4975f2787e5", "Devoted Retainer", 1)
}
