package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap_b228_helpers.go — shared shapes of the GAP batch 228 cards
// (#5948), in a file of their own so concurrent batches never collide.

// YouOrAPlayerYoureAttackingHasTheInitiative is "you or a player you're
// attacking has the initiative" (Undercellar Sweep): you hold it, or so does
// a player any creature you control is attacking (not one whose planeswalker
// or battle is attacked, CR 508.6).
func YouOrAPlayerYoureAttackingHasTheInitiative(g *game.Game, you uuid.UUID) bool {
	if YouHaveTheInitiative(g, you) {
		return true
	}
	for p := range PlayersBeingAttacked(g, you) {
		if p != you && YouHaveTheInitiative(g, p) {
			return true
		}
	}
	return false
}
