package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Nezumi Cutthroat — Creature — Rat Warrior {1}{B}, 2/1 (Champions of Kamigawa,
// S82 OLD gap batch d114, #5603):
//
//	"Fear
//	 This creature can't block."
//
// Fear is printed; the block restriction is Ashenmoor Gouger's.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "a323a3af-8a74-433c-8994-707a09ef3a0c",
		Name:            "Nezumi Cutthroat",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"fear"},
		Static:          []game.StaticAbility{effects.RestrictSelf(game.CantBlock)},
	})
}
