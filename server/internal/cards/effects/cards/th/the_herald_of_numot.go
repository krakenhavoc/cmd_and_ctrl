package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Herald of Numot — Legendary Creature — Dragon {U}{R}{W}, 1/3
// (Unknown Event, S82 gap7 f171, #6479):
//
//	"Double strike, vigilance, haste
//	 Whenever The Herald of Numot deals combat damage to a player, create
//	 a Numot, the Devastator token card and shuffle it into your library.
//	 Numot, the Devastators you control have vigilance and haste, and the
//	 "legend rule" doesn't apply to them."
//
// The Numot is a token card (S7-11, game/token_card.go): a card in the
// library, drawn and cast like any Numot, and a token once it is on the
// battlefield. The grant and the exemption read the name live, so a Numot
// from the deck is covered too; another player's Numots are not.
func init() {
	const numot = "Numot, the Devastator"
	numotYouControl := func(target *game.Card, _ *game.Game, source *game.Card) bool {
		return target.Controller == source.Controller && game.PermanentHasName(*target, numot)
	}
	effects.Register(effects.Spec{
		OracleID:        "92008320-088f-4ea1-a690-c5bb83ad7d3f",
		Name:            "The Herald of Numot",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"double strike", "vigilance", "haste"},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisDealsCombatDamageToAPlayer("The Herald of Numot — create a Numot, the Devastator token card and shuffle it into your library",
				effects.Do(effects.CheckTokenCards("The Herald of Numot", effects.CreateTokenCards{Name: numot, N: 1, Zone: game.ZoneLibrary, Shuffle: true}))),
		},
		Static: []game.StaticAbility{{
			Label:          "Numot, the Devastators you control have vigilance and haste.",
			GrantsKeywords: []string{"vigilance", "haste"}, // #7498, ADR 0242
			Layer:          game.Layer6Ability,
			AppliesTo:      numotYouControl,
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				c.Abilities = append(c.Abilities, "vigilance", "haste")
			},
		}},
		LegendRuleExemptions: []game.LegendRuleExemption{{
			Label: "The \"legend rule\" doesn't apply to Numot, the Devastators you control.",
			Whose: game.LegendRuleExemptYourNamed,
			Name:  numot,
		}},
	})
}
