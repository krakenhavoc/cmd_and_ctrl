package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Nameless One — Creature — Wizard Avatar {3}{U}, */* (Onslaught, S82 gap batch
// d048, #5610):
//
//	"Nameless One's power and toughness are each equal to the number of Wizards on the
//	 battlefield.
//	 Morph {2}{U}"
//
// A layer 7a characteristic-defining ability (CR 604.3, 613.4a) over Wizards, read
// live, Nameless One itself included. Face down it is a plain 2/2 with no abilities
// (CR 708.2), so the ability only applies once it is turned up for its {2}{U} morph
// cost.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "bd8d0498-53f9-484c-a59a-78daca468859",
		Name:             "Nameless One",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{2}{U}")},
		Static: []game.StaticAbility{{
			Label:     "Nameless One's power and toughness are each equal to the number of Wizards on the battlefield.",
			Layer:     game.Layer7PT,
			SubLayer:  game.SubLayer7A_CDA,
			AppliesTo: effects.SelfOnly,
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
				n := effects.CmdrB5CountBattlefield(g, source.Controller, func(x game.Card) bool { return x.HasSubtypeWord("Wizard") })
				c.Power, c.Toughness = n, n
			},
		}},
	})
}
