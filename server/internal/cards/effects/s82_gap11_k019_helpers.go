package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap11_k019_helpers.go — S82 GAP11 batch k019 (#6479).

// CastsTogetherCondition is the cast condition of a card cast together
// with another as one spell (Spec.CastsTogetherWith, B.F.M.): the card is
// cast from its owner's hand, and the other card is in that hand too. It
// reads the caster's own hand, which the cant_cast flag shows only on the
// caster's own hidden card.
func CastsTogetherCondition(g *game.Game, controller uuid.UUID, card game.Card) bool {
	z := g.FindCardZoneForEffect(card.InstanceID)
	if z == nil || z.Kind != game.ZoneHand || card.Owner != controller {
		return false
	}
	return g.CastsTogetherPartnerInHandForEffect(controller, card) != uuid.Nil
}
