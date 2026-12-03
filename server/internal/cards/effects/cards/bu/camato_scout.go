package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Camato Scout — Creature — Merfolk {1}{U}{U}, 2/3 (Astral, digital):
//
//	"As Camato Scout enters, choose a basic land type at random. Camato
//	 Scout has landwalk of the chosen type."
//
// The type is one of Plains, Island, Swamp, Mountain or Forest drawn from the
// keyed pick stream as the Scout enters (game.ChooseRandomOptionForEffect,
// stored as the permanent's chosen option). The landwalk is one layer-6 static
// over the Scout itself that reads that option, so before the draw there is
// none and a Scout that leaves and returns is drawn again (CR 400.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2f05cfc0-6029-4618-8d79-39cd0a6a3b5f",
		Name:         "Camato Scout",
		Completeness: effects.CompletenessFull,
		AsEnters: func(card *game.Card, ctx *effects.Context) error {
			ctx.Game.ChooseRandomOptionForEffect(card.Controller, card.InstanceID, game.BasicLandTypes)
			return nil
		},
		Static: []game.StaticAbility{{
			Label:     "This creature has landwalk of the chosen type.",
			Layer:     game.Layer6Ability,
			AppliesTo: effects.ThisPermanent,
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, source *game.Card) {
				if token := game.LandwalkToken(source.ChosenOption); token != "" {
					c.Abilities = game.AppendKeywordAbility(c.Abilities, token)
				}
			},
		}},
	})
}
