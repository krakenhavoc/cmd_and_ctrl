package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// actualize.go is S82 seam S7-16 (#6479), the catalog face of MTG Arena's
// "Actualize" (Alchemy: Reality Fracture, set yfra): "Actualize — Whenever
// you cast a spell that isn't from your starting deck, <effect>."
//
// Actualize is an ability word. The pinned Comprehensive Rules do not list
// it (CR 207.2c lists the paper ones), and an ability word has no rules
// meaning of its own (CR 207.2c), so the trigger is the sentence after the
// dash. Its condition is S7-06's provenance (starting_deck.go,
// NotFromYourStartingDeck, CR 103.2a): a conjured card, a card brought in
// from outside the game, a card another player owns, and a copy of a card
// cast as a spell all match; a card that began the game in the caster's
// deck does not. The spell is checked as it is cast (the EventCast event),
// so where it was cast from does not matter.
//
// The other half of the seam's title, "empower Jace N", is CR 701.71a and
// was already EmpowerJace (empower_jace.go, ADR 0139): the plan's note that
// it is a perpetual buff to Jace cards was wrong, so nothing new is needed
// for it. The seam adds no game state and no route from Game to a func.

// Actualize is "Actualize — Whenever you cast a spell that isn't from your
// starting deck, <effect>."
func Actualize(label string, effect Effect) game.TriggeredAbility {
	return WheneverYouCast(NotFromYourStartingDeck, label, effect)
}
