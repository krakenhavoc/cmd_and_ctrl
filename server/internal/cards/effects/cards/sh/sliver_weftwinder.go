package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sliver Weftwinder — Legendary Creature — Sliver {W}{U}{B}{R}{G}, 7/7 (Alchemy:
// Edge of Eternities, Arena; S82 gap7 batch f209, #6479):
//
//	"Sliver cards in your hand have warp {3}.
//	 Sliver creatures you control have "When this creature enters, conjure a
//	 random card from the Slivers Spellbook into the top five cards of your
//	 library at random, then draw a card."
//	 Warp {3}"
//
// Warp {3} is the shared constructor. The first line is a granted
// alternative cost (WarpForSliverCardsInHand): derived from the battlefield on
// every cast query, so it lasts as long as the Weftwinder is under its
// controller's control and reaches only Sliver cards in that controller's hand.
// The second is a granted triggered ability (ADR 0093) on the controller's
// Slivers, the Weftwinder included: the card is a random one of the checked-in
// spellbook (S7-18, spellbooks.go), conjured into the library at a random place
// among its top five (the keyed pick stream, so a restore replays it); the draw
// follows.
//
// No simplification.
const sliverWeftwinderGrant = "sliver-weftwinder/conjure-and-draw"

func init() {
	const text = "When this creature enters, conjure a random card from the Slivers Spellbook into the top five cards of your library at random, then draw a card."
	book := effects.CheckSpellbook("Sliver Weftwinder")
	effects.Register(effects.Spec{
		OracleID:                "2313b5f6-c6e0-4a99-acf6-62b227449bfc",
		Name:                    "Sliver Weftwinder",
		Completeness:            effects.CompletenessFull,
		AlternativeCosts:        []game.AlternativeCost{effects.Warp("{3}")},
		GrantedAlternativeCosts: []game.GrantedAlternativeCost{effects.WarpForSliverCardsInHand("{3}")},
		Grants: []effects.AbilityGrant{{
			Key: sliverWeftwinderGrant,
			Triggered: []game.TriggeredAbility{
				effects.WhenThisEnters("Sliver Weftwinder — conjure a random card from the Slivers Spellbook into the top five cards of your library at random, then draw a card",
					effects.Do(
						effects.CheckConjure("Sliver Weftwinder", effects.Conjure{Names: effects.Spellbook(book), AtRandom: true, Zone: game.ZoneLibrary, RandomTopN: 5}),
						effects.DrawCards{N: 1},
					)),
			},
			Text: text,
		}},
		Static: []game.StaticAbility{
			effects.Labelled(effects.TribalAbilityGrant(effects.TribeFilter{Tribes: []string{"Sliver"}, YoursOnly: true}, sliverWeftwinderGrant),
				"Sliver creatures you control have \""+text+"\""),
		},
	})
}
