package game

import "github.com/google/uuid"

// token_card_owner.go — Claire D'Loon, Joy Sculptor (S82 GAP7 f177, #6479):
// "When Claire D'Loon enters, for the rest of the game, tokens you own become
// cards that are still tokens. (They continue to exist after they leave the
// battlefield.)"
//
// From then on a token the player owns is not swept away by CR 704.5d when it
// is in another zone: the state check turns it into a token card
// (token_card.go) instead, which is a card off the battlefield and a token on
// it, so it can be drawn, cast, returned or put back onto the battlefield.
// The player flag is Player.TokensAreCards; tokens that had already ceased to
// exist stay gone.

// SetTokensAreCardsForEffect is "for the rest of the game, tokens you own
// become cards that are still tokens". Caller must hold g.mu (the
// effect_api.go convention).
func (g *Game) SetTokensAreCardsForEffect(player uuid.UUID) {
	if p := g.playerByIDLocked(player); p != nil {
		p.TokensAreCards = true
	}
}

// tokenIsOwnedByTokenCardPlayerLocked reports whether the token `c`, in the
// zone of `zoneOwner`, belongs to a player whose tokens are cards.
func (g *Game) tokenIsOwnedByTokenCardPlayerLocked(c *Card, zoneOwner uuid.UUID) bool {
	owner := c.Owner
	if owner == uuid.Nil {
		owner = zoneOwner
	}
	p := g.playerByIDLocked(owner)
	return p != nil && p.TokensAreCards
}
