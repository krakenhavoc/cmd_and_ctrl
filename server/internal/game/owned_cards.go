package game

import "github.com/google/uuid"

// OwnedCardsMatchingForEffect is every card `owner` owns that `match`
// accepts, in every zone of the game ("each card you own with {X} in its
// mana cost"): the battlefield and the stack, exile, and every player's
// library, hand, graveyard and command zone. A token, a copy of a card
// and a card outside the game are not cards in it (CR 400.11, 111.7), as
// for OwnedCardsNamedForEffect. `match` reads the card where it sits.
//
// Caller must hold g.mu.
func (g *Game) OwnedCardsMatchingForEffect(owner uuid.UUID, match func(c Card) bool) []uuid.UUID {
	var out []uuid.UUID
	g.eachIndexedZoneLocked(func(_ cardSlot, _ int, z *Zone) bool {
		for i := range z.Cards {
			c := &z.Cards[i]
			if c.Owner != owner || c.CardCopy || c.PrepareCopy || IsTokenPtr(c) {
				continue
			}
			if match(*c) {
				out = append(out, c.InstanceID)
			}
		}
		return false
	})
	return out
}
