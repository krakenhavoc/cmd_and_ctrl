package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam6_h_helpers.go — shared helpers of the S82 GAP6 group H seams
// (Mystery Booster 2 playtest cards, #5465).

// ExileTopFaceDownLinkedFrom exiles the top n cards of `player`'s library
// one at a time, face down and linked to `source` (CR 406.3, 607.2a:
// nobody may look at them, and "cards exiled with <this>" finds them).
// A library with fewer cards gives up what it has. Expert-Level Safe's
// exile, and Lich's Duel Mastery's shields.
func ExileTopFaceDownLinkedFrom(g *game.Game, source, player uuid.UUID, n int) error {
	for i := 0; i < n; i++ {
		p := g.PlayerByIDForEffect(player)
		if p == nil || p.Library == nil || len(p.Library.Cards) == 0 {
			return nil
		}
		top := p.Library.Cards[len(p.Library.Cards)-1].InstanceID
		if _, err := g.ExileFaceDownLinkedForEffect(source, player, top); err != nil {
			return err
		}
	}
	return nil
}
