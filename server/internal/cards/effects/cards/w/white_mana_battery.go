package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// White Mana Battery — Artifact {4} (Legends, S82 OLD batch 874, #5639):
//
//	"{2}, {T}: Put a charge counter on this artifact.
//	 {T}, Remove any number of charge counters from this artifact: Add {W},
//	 then add an additional {W} for each charge counter removed this way."
//
// Black Mana Battery's shape in another color (OldB874ManaBattery). No
// simplification.
func init() {
	effects.Register(effects.OldB874ManaBattery("cf58682f-c305-4803-b54b-37f0841788e9", "White Mana Battery", "W"))
}
