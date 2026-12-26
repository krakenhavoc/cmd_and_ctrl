package suite

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestUntargetedFinale8414 pins judged86's Finale of Promise window
// (#8414): with only an enchantment in the graveyard, Finale of Promise
// for X=8 picks no target and does nothing, so it is not cast over
// Garruk's Uprising, Beast Within or Tireless Tracker. It passes with
// Config.RefuseUntargetedEmptyCast and is missed with it off.
func TestUntargetedFinale8414(t *testing.T) {
	check7652(t, issue7652Position(t, "judged-53b0dded-828-s0"), func(c *heuristic.Config) { c.RefuseUntargetedEmptyCast = false })
}
