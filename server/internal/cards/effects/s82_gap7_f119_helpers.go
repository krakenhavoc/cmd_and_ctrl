package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f119_helpers.go — S82 GAP7 batch f119 (#6479): perpetual changes
// (seam S7-04) that reach every card a player owns off the battlefield.

// Gap7OwnedCardsOffBattlefield lists the cards `owner` owns that sit in a hand,
// a library, a graveyard, exile or the command zone and satisfy `match`
// ("all creature cards you own"). A permanent is not a card (CR 108.1), so the
// battlefield is not read.
func Gap7OwnedCardsOffBattlefield(g *game.Game, owner uuid.UUID, match func(c game.Card) bool) []uuid.UUID {
	var ids []uuid.UUID
	add := func(z *game.Zone) {
		if z == nil {
			return
		}
		for _, c := range z.Cards {
			if c.Owner == owner && match(c) {
				ids = append(ids, c.InstanceID)
			}
		}
	}
	for _, p := range g.Seats {
		if p == nil {
			continue
		}
		add(p.Hand)
		add(p.Library)
		add(p.Graveyard)
		add(p.Command)
	}
	add(g.Exile)
	return ids
}

// Gap7SmallCreatureCard is the quality "creature card with mana value 2 or
// less".
func Gap7SmallCreatureCard(c game.Card) bool { return c.IsCreature() && c.ManaValue() <= 2 }
