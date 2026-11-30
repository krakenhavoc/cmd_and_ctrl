package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Green Mana Battery — Artifact {4} (Legends, S82 OLD batch 874, #5639):
//
//	"{2}, {T}: Put a charge counter on this artifact.
//	 {T}, Remove any number of charge counters from this artifact: Add {G},
//	 then add an additional {G} for each charge counter removed this way."
//
// Black Mana Battery's shape in another color (OldB874ManaBattery). No
// simplification.
func init() {
	effects.Register(effects.OldB874ManaBattery("b953d19f-6ba7-4aee-b353-c60dc9572610", "Green Mana Battery", "G"))
}
