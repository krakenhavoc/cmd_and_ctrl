package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d054_helpers.go — shared by the Onslaught gap batch d054 (#5610).

// OldD054PlagueCounter is the counter Withering Hex puts on itself.
const OldD054PlagueCounter = "plague"

// OldD054PlagueCountersOnSource is the number of plague counters on the
// source, read live on every recompute.
func OldD054PlagueCountersOnSource(_ *game.Game, source *game.Card) int {
	return source.Counters[OldD054PlagueCounter]
}
