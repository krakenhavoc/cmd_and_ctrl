package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Cantivore — Creature — Lhurgoyf {1}{W}{W}, */* (Odyssey, S82 gap batch d011,
// #5613):
//
//	"Vigilance
//	 Cantivore's power and toughness are each equal to the number of enchantment
//	 cards in all graveyards."
//
// A layer 7a characteristic-defining ability (CR 604.3, 613.4a) read live from
// every graveyard (Mortivore's shape).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "2ed5083e-1c58-48c0-8413-390971021d94",
		Name:            "Cantivore",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"vigilance"},
		Static: []game.StaticAbility{{
			Label:     "Power and toughness are each equal to the number of enchantment cards in all graveyards.",
			Layer:     game.Layer7PT,
			SubLayer:  game.SubLayer7A_CDA,
			AppliesTo: effects.SelfOnly,
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, _ *game.Card) {
				n := effects.OldD011EnchantmentCardsInAllGraveyards(g)
				c.Power = n
				c.Toughness = n
			},
		}},
	})
}
