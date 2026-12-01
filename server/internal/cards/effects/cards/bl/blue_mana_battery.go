package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Blue Mana Battery — Artifact {4} (Legends, S82 OLD batch 874, #5639):
//
//	"{2}, {T}: Put a charge counter on this artifact.
//	 {T}, Remove any number of charge counters from this artifact: Add {U},
//	 then add an additional {U} for each charge counter removed this way."
//
// Black Mana Battery's shape in another color (OldB874ManaBattery). No
// simplification.
func init() {
	effects.Register(effects.OldB874ManaBattery("79e91e8a-cee7-411b-b0a3-d3383c0d4a43", "Blue Mana Battery", "U"))
}
