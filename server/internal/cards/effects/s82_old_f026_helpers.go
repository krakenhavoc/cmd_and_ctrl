package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// YouRolledAtLeast is "whenever you roll an N or higher on a die" (Chittering
// Doom, Ground Pounder, Steel Squirrel, Willing Test Subject): one EventRollDie
// of the source's controller whose result, the natural result plus the roll's
// modifier (CR 706.2), is at least n. A planar die has no number (CR 706.7).
func YouRolledAtLeast(n int) When {
	return func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
		return ev.Kind == game.EventRollDie && ev.PlanarFace == "" && ev.Actor != uuid.Nil &&
			ev.Actor == source.Controller && ev.RollResult() >= n
	}
}
