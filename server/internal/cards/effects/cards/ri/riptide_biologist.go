package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Riptide Biologist — Creature — Human Wizard {1}{U}, 1/2 (Onslaught, S82, #5610):
//
//	"Protection from Beasts
//	 Morph {2}{U}"
//
// Protection from a creature type is printed data (Dragon Hunter's
// spelling); the face-down cast and the turn-up are the keyword's.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "fe378f26-5c80-4548-8127-10724ac0c452",
		Name:             "Riptide Biologist",
		Completeness:     effects.CompletenessFull,
		PrintedKeywords:  []string{"protection from Beasts"},
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{2}{U}")},
	})
}
