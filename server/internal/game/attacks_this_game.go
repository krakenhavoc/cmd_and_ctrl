package game

import "github.com/google/uuid"

// TimesAttackedThisGame is how many times the battlefield object `cardID`
// names has been declared as an attacker since it entered the battlefield
// (Rampaging Ursaguana's "each time this creature attacked this game"). A
// permanent that left and came back is a new object and counts from zero
// (CR 400.7). Zero for a card that is not on the battlefield.
//
// Caller must hold either lock.
func (g *Game) TimesAttackedThisGame(cardID uuid.UUID) int {
	if i := findCardOnBattlefield(g, cardID); i >= 0 {
		return g.Battlefield.Cards[i].TimesAttacked
	}
	return 0
}
