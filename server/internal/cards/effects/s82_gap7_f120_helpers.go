package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f120_helpers.go — S82 GAP7 batch f120 (#6479): perpetual changes
// (seam S7-04) on a countered spell's namesakes.

// Gap7SameNameCardsInZonesOf lists the cards named `name` in `player`'s
// graveyard, hand and library ("each card in its controller's graveyard, hand,
// and library with the same name as that spell").
func Gap7SameNameCardsInZonesOf(g *game.Game, player uuid.UUID, name string) []uuid.UUID {
	p := g.PlayerByIDForEffect(player)
	if p == nil {
		return nil
	}
	var ids []uuid.UUID
	for _, z := range []*game.Zone{p.Graveyard, p.Hand, p.Library} {
		if z == nil {
			continue
		}
		for _, c := range z.Cards {
			if game.CardNameMatches(c, name) {
				ids = append(ids, c.InstanceID)
			}
		}
	}
	return ids
}
