package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Covert Blue Mage — Legendary Creature — Human Rogue {2}{U}, 1/1
// (Unknown Event playtest):
//
//	"If The Covert Blue Mage is your commander, your starting deck can
//	 contain any number of cards beyond the maximum deck size. (For
//	 example, your deck can be 120 cards.)
//	 When The Covert Blue Mage enters, create a colorless Equipment
//	 artifact token named Covert Sunglasses. It has "Equipped creature
//	 can't be blocked" and equip {2}{W/U}."
//
// The deck rule is the deck checker's (deck/commander_deck_rules.go reads
// it off the oracle text). Covert Sunglasses is a token its own text
// describes in full (S82 seams S8-36 and S9-01, Q18 (a)): a colorless
// artifact named Covert Sunglasses with the subtype Equipment, the static
// "Equipped creature can't be blocked" and equip {2}{W/U}, registered with
// RegisterSelfDefinedToken so its abilities live under its token key.
//
// No simplification.
func init() {
	const oracle = "c51a0ccb-220d-46f6-9813-62f2d36356a5"
	sunglasses := effects.RegisterSelfDefinedToken(oracle, effects.TokenTemplate{
		Slug:      "covert-sunglasses",
		Card:      game.Card{Name: "Covert Sunglasses", TypeLine: "Token Artifact — Equipment"},
		Text:      "Equipped creature can't be blocked.\nEquip {2}{W/U}",
		Static:    []game.StaticAbility{effects.RestrictAttached(game.CantBeBlocked)},
		Activated: effects.ActivatedShapes([]effects.ActivatedAbility{effects.EquipAbility("{2}{W/U}")}),
	})
	effects.Register(effects.Spec{
		OracleID:     oracle,
		Name:         "The Covert Blue Mage",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("The Covert Blue Mage — create a colorless Equipment artifact token named Covert Sunglasses",
				func(g *game.Game, item *game.StackItem) error {
					return g.CreateTokenForEffect(item.Controller, effects.NewContext(g, item).TextToken(sunglasses), 1)
				}),
		},
	})
}
