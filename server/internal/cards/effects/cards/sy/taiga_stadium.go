package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Taiga Stadium — Land (Mystery Booster 2 playtest, S82 gap7 batch f043, #6479):
//
//	"Taiga Stadium enters tapped unless you control a white, blue, or black permanent.
//	 {T}: Add {R} or {G}."
//
// A conditional tapped entry (CR 614.1c) read as it enters through the layered colours, and the
// ordinary two-colour tap.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "905925ed-2faa-4423-a273-e59edcd98b92",
		Name:         "Taiga Stadium",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.EntersTappedUnless(effects.OldF043ControlsWhiteBlueOrBlackPermanent)},
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{R|G}",
			Label:    "{T}: Add {R} or {G}.",
		}},
	})
}
