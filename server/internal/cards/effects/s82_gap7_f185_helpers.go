package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f185_helpers.go — shared shapes of S82 GAP7 batch f185
// (#6479), the first cards built on seam S7-13 (conjure a duplicate).

// PowerOrToughnessIs passes when the card's current power or its current
// toughness is n ("creature card with power or toughness 1", Legion
// Reconsecrator). A card off the battlefield is read with its perpetual
// changes folded in (game/perpetual.go).
func PowerOrToughnessIs(n int) CardPredicate {
	return func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
		return c.CurrentPower() == n || c.CurrentToughness() == n
	}
}
