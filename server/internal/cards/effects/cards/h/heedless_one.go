package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Heedless One — Creature — Elf Avatar {3}{G}, */* (Onslaught, S82 gap batch d045,
// #5610):
//
//	"Trample
//	 Heedless One's power and toughness are each equal to the number of Elves on
//	 the battlefield."
//
// A layer 7a characteristic-defining ability (CR 604.3, 613.4a), read live: every
// Elf on the battlefield counts whoever controls it, Heedless One itself included.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "c4ec45e9-1a4d-42a0-beca-e4dcdfc88fa3",
		Name:            "Heedless One",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample"},
		Static: []game.StaticAbility{{
			Label:     "Heedless One's power and toughness are each equal to the number of Elves on the battlefield.",
			Layer:     game.Layer7PT,
			SubLayer:  game.SubLayer7A_CDA,
			AppliesTo: effects.SelfOnly,
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
				n := effects.CmdrB5CountBattlefield(g, source.Controller, func(x game.Card) bool { return x.HasSubtypeWord("Elf") })
				c.Power, c.Toughness = n, n
			},
		}},
	})
}
