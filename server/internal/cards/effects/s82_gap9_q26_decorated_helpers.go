package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap9_q26_decorated_helpers.go — Topdeck the Halls' "decorated" (S82
// gap9, owner answer Q26 a): "Decorated cards include premiums, promos, and
// cards with alternate frames or art." The fact is stamped on the printing
// by the deck importer (game.PrintedFacts.Decorated); a token, a copy and a
// card no deck list named are never decorated.

// DecoratedCard matches a decorated card or permanent.
func DecoratedCard() CardPredicate {
	return func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return c.PrintedDecorated() }
}

// MiracleForDecoratedCardsInYourHand is "Decorated cards in your hand have
// miracle {cost}" (Topdeck the Halls): Lorehold's granted miracle over the
// decorated cards. A land is never offered the reveal.
func MiracleForDecoratedCardsInYourHand(cost string) game.GrantedAlternativeCost {
	return grantedMiracleInYourHand(cost, game.PermissionFilter{DecoratedOnly: true},
		"Decorated cards in your hand")
}
