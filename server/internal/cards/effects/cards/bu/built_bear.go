package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/deck"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Built Bear — Creature — Bear {1}{G}, 2/2 (Mystery Booster 2 playtest; S82
// GAP10 batch j002, seam S10-01, #6479):
//
//	"Legacy (During deckbuilding, circle any number of the following. You
//	 can spend 1 point for free. For every 2 points spent beyond that,
//	 increase this card's mana cost by {1}.)
//	 1 point each → Flash; deathtouch; reach; vigilance; or ward {2}
//	 2 points → {T}: Add one mana of any color.
//	 3 points each → +1/+1; or +0/+2
//	 4 points → When this creature enters the battlefield, draw a card."
//
// The circles are a deck-building choice (S9-07, written "{choice: deathtouch,
// mana, +1/+1}" in the deck text) that the seated card IS in every zone
// (deck/deck_choices_seat.go): the mana cost grows by {1} for every 2 points
// past the free one, +1/+1 and +0/+2 are its power and toughness, the four
// keywords are its printed keywords, and ward {2}, the mana ability and the
// enters draw are the three bundles below, granted as copiable values. An
// uncircled Built Bear is a vanilla 2/2 for {1}{G}.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9a422c31-817d-4a86-b54b-720de3a4c50d",
		Name:         "Built Bear",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{
			{
				Key:       deck.BuiltBearWardGrant,
				Text:      "Ward {2}",
				Triggered: []game.TriggeredAbility{effects.Ward(effects.WardMana("{2}"), "Built Bear — ward {2}")},
			},
			effects.AnyColorManaGrant(deck.BuiltBearManaGrant),
			{
				Key:  deck.BuiltBearDrawGrant,
				Text: "When this creature enters the battlefield, draw a card.",
				Triggered: []game.TriggeredAbility{
					effects.WhenThisEnters("Built Bear — draw a card", effects.Do(effects.DrawCards{N: 1})),
				},
			},
		},
	})
}
