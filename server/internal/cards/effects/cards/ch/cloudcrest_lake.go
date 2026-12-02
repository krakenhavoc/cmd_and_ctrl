package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Cloudcrest Lake — Land (Champions of Kamigawa, S82 #5603):
//
//	"{T}: Add {C}.
//	 {T}: Add {W} or {U}. This land doesn't untap during your next untap step."
//
// The painless "freezing" land of the Thalakos Lowlands shape (Mogg Hollows,
// Rootwater Depths): the coloured ability taps the land and it skips its next
// untap step.
//
// No simplification.
func init() {
	effects.Register(effects.S82OldB763FreezingLand("8df14d53-472c-416e-93c6-6c0b7f9b614e", "Cloudcrest Lake", "W", "U"))
}
