package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Reckless One — Creature — Goblin Avatar {3}{R}, */* (Onslaught, S82 gap batch
// d048, #5610):
//
//	"Haste
//	 Reckless One's power and toughness are each equal to the number of Goblins on the
//	 battlefield."
//
// Heedless One's layer 7a characteristic-defining ability (CR 604.3, 613.4a) over
// Goblins: every Goblin on the battlefield counts whoever controls it, Reckless One
// itself included, read through the layered view.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "6c8a8a7a-ee4f-4005-b6a2-fc418e396748",
		Name:            "Reckless One",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"haste"},
		Static: []game.StaticAbility{{
			Label:     "Reckless One's power and toughness are each equal to the number of Goblins on the battlefield.",
			Layer:     game.Layer7PT,
			SubLayer:  game.SubLayer7A_CDA,
			AppliesTo: effects.SelfOnly,
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
				n := effects.CmdrB5CountBattlefield(g, source.Controller, func(x game.Card) bool { return x.HasSubtypeWord("Goblin") })
				c.Power, c.Toughness = n, n
			},
		}},
	})
}
