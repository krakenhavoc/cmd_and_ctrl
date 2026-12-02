package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d041_helpers.go — shared pieces of Onslaught gap batch d041
// (#5610, S82).

// S82OldD041ACreatureEntered is "a creature enters", under anyone's control
// (Death Match, Pandemonium): an ETB event whose card is a creature now.
func S82OldD041ACreatureEntered(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventETB || ev.CardID == uuid.Nil {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && c.IsCreature()
}
