package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Horizon Seeker — Legendary Creature — Human Gamer {W}{U}{B}{R}{G}, 0/0
// (Unknown Event playtest, S82 gap8 g024, seam S8-12, #6479):
//
//	"Horsemanship
//	 The Horizon Seeker gets +1/+1 for each different named keyword and
//	 ability word among permanents you control and instant or sorcery cards
//	 in your graveyard. (For example, flying, landfall, and scry count.
//	 Flavor words, like "Magical Tinkering", or game terms like "enchant
//	 creature" and "mana" do not.)"
//
// The names are S8-12's keywords and ability words of each object (its
// oracle text's, through its oracle ID, Scryfall's list of keyword
// abilities, keyword actions and ability words; and for a permanent the
// keywords its layers give it), each counted once however many objects have
// it; "protection from red" and "from blue" are one name, protection.
// Enchant is left out, as the card says. Its own horsemanship counts.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "e6b3188b-3648-4fbb-866a-766e50e79c3b",
		Name:            "The Horizon Seeker",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"horsemanship"},
		Static: []game.StaticAbility{{
			Label:     "The Horizon Seeker gets +1/+1 for each different named keyword and ability word among permanents you control and instant or sorcery cards in your graveyard.",
			Layer:     game.Layer7PT,
			SubLayer:  game.SubLayer7C_Modify,
			AppliesTo: effects.SelfOnly,
			Apply: func(c *game.Characteristic, self *game.Card, g *game.Game, _ *game.Card) {
				n := effects.DifferentKeywordsAmongYourPermanentsAndGraveyardSpells(g, self.Controller)
				c.Power += n
				c.Toughness += n
			},
		}},
	})
}
