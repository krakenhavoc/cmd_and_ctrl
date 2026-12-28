package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Monkey Monkey Monkey — Creature — Monkey {3}{G}, 1/1 (Unhinged, S82 f162,
// #6479):
//
//	"As this creature enters, choose a letter.
//	 This creature gets +1/+1 for each nonland permanent whose name begins with
//	 the chosen letter."
//
// The letter is a CR 614.12 as-enters choice among A to Z kept on the
// permanent (Card.ChosenOption); until it is answered nothing is counted.
// The count is every nonland permanent on the battlefield, whoever controls
// it, itself included when its name begins with the letter ("Monkey ...").
// "Begins with" is CR 123.6d's reading.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "74fd970e-ccfe-43f0-9a47-6a037b0ecd21",
		Name:         "Monkey Monkey Monkey",
		Completeness: effects.CompletenessFull,
		AsEnters:     effects.ChooseOptionAsEnters("Monkey Monkey Monkey", effects.LetterWords()...),
		Static: []game.StaticAbility{{
			Label:    "Gets +1/+1 for each nonland permanent whose name begins with the chosen letter.",
			Layer:    game.Layer7PT,
			SubLayer: game.SubLayer7C_Modify,
			AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.InstanceID == source.InstanceID && source.ChosenOption != ""
			},
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
				n := effects.NonlandPermanentsNamedWithLetter(g, source.Controller, source.ChosenOption)
				c.Power += n
				c.Toughness += n
			},
		}},
	})
}
