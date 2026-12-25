package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// graveyard_target_order.go is Config.GraveyardTargetOrder (#8024): the
// place a card in a graveyard takes in TargetOrder.
//
// TargetOrder scored a graveyard card zero, on the premise that a
// graveyard clause has a handful of candidates and the enumerator's cap
// (legal.Options.MaxExpansionPerSource, 12) never bites on it. A row that
// targets "a card from a graveyard" has one candidate per card in every
// graveyard at the table, and by the middle of a Commander game that is
// forty. The cap then kept the engine's own walk: the first seat's
// graveyard, oldest card first. Scavenging Ooze at seed 8181206 round 12
// was offered twelve cards of golgari-reanimator's 23 and exiled Viscera
// Seer; Sheoldred, Whispering One, Meren's best reanimation target, was
// never offered.
//
// The order is by importance, as it is for permanents, and not by what
// the row does: a nonland card by its mana value, a creature card half a
// point ahead of a noncreature card of the same mana value (reanimation
// and recursion fodder), and a land after every nonland card. Choosing
// among the cards offered stays Decide's (graveyardExileValue, the
// returned-card prices).

// graveyardLandOrder is a land's place: after every nonland card, whose
// order is its mana value, zero or more.
const graveyardLandOrder = -1

// graveyardCreatureOrder is what a creature card adds to its mana value.
const graveyardCreatureOrder = 0.5

// graveyardTargetOrder is graveyard card c's place in TargetOrder.
func graveyardTargetOrder(c *protocol.CardView) float64 {
	if isLand(c) && !isCreature(c) {
		return graveyardLandOrder
	}
	v := float64(manaValue(c.ManaCost, 0))
	if isCreature(c) {
		v += graveyardCreatureOrder
	}
	return v
}
