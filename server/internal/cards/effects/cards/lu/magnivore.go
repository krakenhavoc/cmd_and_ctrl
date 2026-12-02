package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Magnivore — Creature — Lhurgoyf {2}{R}{R}, */* (Odyssey, S82 gap batch d016,
// #5613):
//
//	"Haste
//	 Magnivore's power and toughness are each equal to the number of sorcery
//	 cards in all graveyards."
//
// Mortivore's characteristic-defining ability (layer 7a, CR 604.3) read live on
// every recompute, counting sorcery cards in every graveyard.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "882da1c6-7b86-4de0-9161-ce7c50f9c90c",
		Name:            "Magnivore",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"haste"},
		Static: []game.StaticAbility{{
			Label:     "Power and toughness are each equal to the number of sorcery cards in all graveyards.",
			Layer:     game.Layer7PT,
			SubLayer:  game.SubLayer7A_CDA,
			AppliesTo: effects.SelfOnly,
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, _ *game.Card) {
				n := effects.OldD016SorceryCardsInAllGraveyards(g)
				c.Power = n
				c.Toughness = n
			},
		}},
	})
}
