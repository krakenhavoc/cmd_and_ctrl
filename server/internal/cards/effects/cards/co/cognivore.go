package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Cognivore — Creature — Lhurgoyf {6}{U}{U}, */* (Odyssey, S82 gap batch d012,
// #5613):
//
//	"Flying
//	 Cognivore's power and toughness are each equal to the number of instant cards
//	 in all graveyards."
//
// A layer 7a characteristic-defining ability (CR 604.3, 613.4a) read live from
// every graveyard.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "8b4aae48-be01-4b42-8d32-45071650da03",
		Name:            "Cognivore",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Static: []game.StaticAbility{{
			Label:     "Power and toughness are each equal to the number of instant cards in all graveyards.",
			Layer:     game.Layer7PT,
			SubLayer:  game.SubLayer7A_CDA,
			AppliesTo: effects.SelfOnly,
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, _ *game.Card) {
				n := effects.OldD012InstantCardsInAllGraveyards(g)
				c.Power = n
				c.Toughness = n
			},
		}},
	})
}
