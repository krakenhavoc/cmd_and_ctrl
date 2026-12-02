package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Snow-Covered Wastes — Basic Snow Land (Modern Horizons 3, S82 OLD gap batch
// d122, #5467):
//
//	"{T}: Add {C}."
//
// A basic land with no basic land type, so no intrinsic mana ability (CR
// 305.6): its {C} ability is the printed one, and the Spec declares it, as
// Wastes does. The snow supertype is on the type line, so the mana it makes is
// snow mana (CR 205.4g, CR 107.4h) and pays {S}.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:      "46a07b53-ff58-4bd6-80dd-ded2eb0e29a3",
		Name:          "Snow-Covered Wastes",
		Completeness:  effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{effects.PainlessColorless()},
	})
}
