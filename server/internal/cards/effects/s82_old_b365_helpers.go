package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S82OldB365TappedLands is "the number of tapped lands on the battlefield",
// every player's (Ignition Team).
//
// `viewer` is the controller of the counting ability: at an Emperor table
// it sees only the lands within its range of influence (CR 801.11, #9490).
func S82OldB365TappedLands(g *game.Game, viewer uuid.UUID) int {
	return CountSeenOnBattlefield(g, viewer, func(c game.Card) bool { return c.IsLand() && c.Tapped })
}
