package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam8_39_foil_helpers.go — the predicates over a copy's finish
// (S82 seam S8-39, owner answer Q21 c). A deck entry can be marked foil
// (deck.Entry.Foil, "*F*" in a text row); the mark is carried into the
// game as a printed fact (game.PrintedFacts.Foil, Card.PrintedFoil). A
// token, a copy and a card no deck list named carry no mark.

// PremiumCard matches a premium card: Unhinged's word for a foil one
// (Super Secret Tech). The deck entry's foil mark answers it.
func PremiumCard() CardPredicate {
	return func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return c.PrintedFoil() }
}

// PremiumSpell is the cost predicate for "Premium spells": the spell's
// card is a premium (foil) copy.
func PremiumSpell() CostPredicate {
	return func(q game.CostQuery) bool { return q.Card.PrintedFoil() }
}

// ShinyCard matches a shiny card: "Foil cards and Secret Lair cards are
// shiny" (Secret Lair, the plane). A foil-marked copy, or a card whose
// printing is from a Secret Lair product (S7-10).
func ShinyCard() CardPredicate {
	return func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return IsShiny(&c) }
}

// IsShiny is ShinyCard over a card pointer.
func IsShiny(c *game.Card) bool {
	return c != nil && (c.PrintedFoil() || c.PrintedSecretLair())
}
