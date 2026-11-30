package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Red Mana Battery — Artifact {4} (Legends, S82 OLD batch 874, #5639):
//
//	"{2}, {T}: Put a charge counter on this artifact.
//	 {T}, Remove any number of charge counters from this artifact: Add {R},
//	 then add an additional {R} for each charge counter removed this way."
//
// Black Mana Battery's shape in another color (OldB874ManaBattery). No
// simplification.
func init() {
	effects.Register(effects.OldB874ManaBattery("8ceb295c-a611-4ac7-940b-557bf60f8a8b", "Red Mana Battery", "R"))
}
