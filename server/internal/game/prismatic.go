package game

import "slices"

// prismatic.go — the prismatic keyword (S82 GAP8 seam S8-34, #6479; owner
// answer Q16 of s82/GAP8PLAN.md, definitions in
// s82/data/q16_digital_definitions.json).
//
// Prismatic is an Alchemy keyword the Comprehensive Rules do not define.
// Its reminder text is "Mana of any type can be spent to cast prismatic
// spells", the ability that replaced "You may spend mana as though it were
// mana of any color to cast this spell" when Alchemy: Reality Fracture
// errata'd the older cards. No card prints it: it is always granted
// perpetually (Card.PerpetualKeywords), so it follows the card into every
// zone, and the cast reads the card as it is in the zone it is cast from.
//
// It is read in the one cast pricer (printedCostLocked), beside a cast
// permission's "mana of any type" (Hostage Taker), as the same WIDENING:
// every coloured and {C} symbol may be paid by mana of any type, its
// printed colour still preferred, and a snow {S} kept (CR 107.4h). CR
// 609.4b's reading applies, as the reminder text is a spend-as-though
// clause: the cost itself is unchanged, so the price shown stays the
// printed one and a mana value stays the printed one.
//
// Data only: one keyword token, read off the card. Nothing reachable from
// Game, no snapshot or wire change beyond the token in an ability list.

// KeywordPrismatic is prismatic's canonical token.
const KeywordPrismatic = "prismatic"

// HasPrismatic reports whether the card, as it is in its current zone,
// has prismatic.
func HasPrismatic(c *Card) bool {
	if c == nil {
		return false
	}
	return slices.Contains(effectiveOf(c).Abilities, KeywordPrismatic)
}

// prismaticCost is the cost a cast of `card` owes, widened to mana of any
// type when the card is prismatic; `cost` itself otherwise.
func prismaticCost(card Card, cost ParsedCost) ParsedCost {
	if !HasPrismatic(&card) {
		return cost
	}
	return asAnyTypeCost(cost)
}
