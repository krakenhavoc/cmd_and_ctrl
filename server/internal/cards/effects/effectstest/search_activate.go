package effectstest

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// SearchActivatableFor is game.SearchActivatableLocked under the lock
// (S10-17): the rows `seat` may activate while searching its library.
func SearchActivatableFor(g *game.Game, seat uuid.UUID) []game.SearchActivation {
	var out []game.SearchActivation
	g.WithWriteLock(func() { out = g.SearchActivatableLocked(seat) })
	return out
}
