package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Tranquil Garden — Land (Champions of Kamigawa, #5603): "{T}: Add {C}. {T}:
// Add {G} or {W}. This land doesn't untap during your next untap step." The
// Tempest freezing land (Rootwater Depths' shape).
func init() {
	effects.Register(effects.S82OldB763FreezingLand("d9dfef08-b824-4d56-a0e9-3dcefb7e4612", "Tranquil Garden", "G", "W"))
}
