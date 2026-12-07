package game

import "github.com/google/uuid"

// deck_choices.go — S82 seam S9-07 (#6479, owner answer Q7 (a)): the
// choices a card's owner made for it while building the deck
// (Card.DeckChoices), read by the card's own abilities.

// DeckChoicesForEffect is the deck-building choice of the card with this
// instance ID, in whatever zone it is, or nil (a token, a copy, a card no
// deck named, a card no zone holds). Read-only; caller holds g.mu, as for
// every *ForEffect accessor, and the auto-tapper's read lock is enough.
func (g *Game) DeckChoicesForEffect(cardID uuid.UUID) []string {
	z, i := g.locateCardLocked(cardID)
	if z == nil || i < 0 || i >= len(z.Cards) {
		return nil
	}
	return z.Cards[i].DeckChoices
}

// DeckChoiceAt is the i-th value of a card's deck-building choice, or ""
// when it made none.
func DeckChoiceAt(c Card, i int) string {
	if i < 0 || i >= len(c.DeckChoices) {
		return ""
	}
	return c.DeckChoices[i]
}
