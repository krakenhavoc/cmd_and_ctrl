package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// starting_deck.go is the catalog face of S82 seam S7-06 (#6479,
// game/starting_deck.go): a card's provenance and "cards you own named X".
// The start-of-game rule "you may start the game with this in your opening
// hand" is Spec.StartInOpeningHand.

// NotFromYourStartingDeck is "a spell that isn't from your starting deck"
// (Alchemy's actualize, Ursine Guide): the card did not begin the game in
// the caster's starting deck (CR 103.2a). A conjured card, a card brought
// in from outside the game, a card another player owns, a copy of a card
// and a token all match.
func NotFromYourStartingDeck(g *game.Game, caster uuid.UUID, c game.Card) bool {
	return !g.FromStartingDeckOf(c, caster)
}

// OwnedCardsNamed is every card `owner` owns named `name` in every zone of
// the game ("all cards you own named X"). Caller holds the game lock, as
// every effect does.
func OwnedCardsNamed(g *game.Game, owner uuid.UUID, name string) []uuid.UUID {
	return g.OwnedCardsNamedForEffect(owner, name)
}
