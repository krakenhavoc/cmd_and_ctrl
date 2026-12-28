package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Thunderbond Vanguard — Creature — Human Warrior {2}{W}, */* (Tarkir:
// Dragonstorm alchemy, S82 GAP9 h018, S9-10, #6479):
//
//	"Thunderbond Vanguard's power and toughness are each equal to the
//	 number of creatures you control.
//	 Each creature token you control enters as a copy of this creature."
//
// Crusader of Odric's characteristic-defining ability (layer 7a), and
// Essence of the Wild's static enters-as replacement (#6262, CR 614.1c,
// CR 707.2) narrowed to creature tokens. A token entering as a copy is a
// Thunderbond Vanguard, with both abilities of its own.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5728bbea-74ae-4f55-9d59-43ce8d11c895",
		Name:         "Thunderbond Vanguard",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Label:               "Thunderbond Vanguard's power and toughness are each equal to the number of creatures you control.",
			Layer:               game.Layer7PT,
			SubLayer:            game.SubLayer7A_CDA,
			GrowsWithPermanents: true,
			AppliesTo:           effects.SelfOnly,
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
				n := effects.B04CreaturesControlled(g, source.Controller)
				c.Power, c.Toughness = n, n
			},
		}},
		Replacements: []game.ReplacementEffect{
			effects.CreatureTokensYouControlEnterAsCopyOfThis("Each creature token you control enters as a copy of this creature."),
		},
	})
}
