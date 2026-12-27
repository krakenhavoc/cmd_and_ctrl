package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Dilu Horse — Legendary Creature — Horse {2}{G}, 2/2 (Unknown Event,
// #6479):
//
//	"Horsemanship (This creature can't be blocked except by creatures with
//	 horsemanship.)
//	 Commanders you control have horsemanship.
//	 Partner (You can have two commanders if both have partner.)"
//
// "Commanders you control" are permanents on the battlefield carrying the
// commander designation (CR 903.3d), the Horse itself among them when it is
// one; a token is never a commander. Partner is a deck-construction rule
// (internal/deck/partner.go) and does nothing in play, as printed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "d8fb309d-e3c9-4d51-8596-baae80b130a1",
		Name:            "The Dilu Horse",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"horsemanship", "partner"},
		Static: []game.StaticAbility{{
			Label: "Commanders you control have horsemanship.",
			Layer: game.Layer6Ability,
			AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.CommanderForEffect() && !target.IsToken() && target.Controller == source.Controller
			},
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				effects.AppendKeywordsTo(c, []string{"horsemanship"})
			},
		}},
	})
}
