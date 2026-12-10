package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Barry's Land — Basic Land — Cloud (Mystery Booster 2 playtest, GAP9 batch
// h005, #6479):
//
//	"{T}: Add {C}."
//
// A basic land whose only subtype, Cloud, is not one of the basic land types
// that carry an intrinsic mana ability (CR 305.6), so, as Wastes, its {C}
// ability is the printed one and the Spec declares it. Being basic, a deck
// deck may hold any number of it (CR 903.5b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:      "195287aa-cdb6-496f-b796-2bfdc7a6e0c9",
		Name:          "Barry's Land",
		Completeness:  effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{effects.PainlessColorless()},
	})
}
