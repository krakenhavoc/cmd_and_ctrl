package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Wondrous Architect (Unknown Event playtest card; S82 GAP9 h015, seam
// S9-07):
//
//	If The Wondrous Architect is your commander, your deck may have any
//	number of cards named Urza's Mine, Urza's Power Plant, and Urza's
//	Tower. For each one that isn't in your deck, you may choose a basic
//	land card to become that card before the game begins. (...)
//	Whenever The Wondrous Architect enters or attacks, create a token
//	that's a copy of one of the following, chosen at random: Dark Sphere,
//	Aladdin's Lamp, Jayemdae Tome, Chaos Orb, Time Vault, or Sol Ring.
//
// The deck rule and the basic land choice are the deck checker's and the
// importer's (deck/commander_deck_rules.go, deck/deck_choices.go: the
// commander row's "{choice: Mountain=Urza's Mine}" seats every Mountain as
// an Urza's Mine). The random copy is The Wise Sable's
// (CreateTokenCopyOfRandomOneOf). Owner answers Q2 (a) and Q9: a random
// card is drawn from the C2 catalog, and Chaos Orb, a dexterity card, is
// left out of it for good, so the draw is among the five catalog cards
// (s82/GAP9PLAN.md, S9-07).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "dec02f68-8094-4d02-92fa-d3470277a348",
		Name:         "The Wondrous Architect",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEntersOrAttacks("The Wondrous Architect — create a token that's a copy of a random Power-era artifact",
				func(g *game.Game, item *game.StackItem) error {
					return effects.CreateTokenCopyOfRandomOneOf(effects.NewContext(g, item), []string{
						"397f53f7-f801-4442-a778-2f26ac246b62", // Dark Sphere
						"2aa2f96b-5784-4767-b9ea-b8d9222cb1de", // Aladdin's Lamp
						"39ee576a-0803-4063-9c84-f2b537e4d44c", // Jayemdae Tome
						"99d4d99d-cf56-45aa-aa39-a250695612f2", // Time Vault
						"6ad8011d-3471-4369-9d68-b264cc027487", // Sol Ring
					})
				}),
		},
	})
}
