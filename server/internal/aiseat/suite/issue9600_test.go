package suite

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestLifelinkBlockerPositions9600 pins bot269's two windows for
// Config.BlockLifelinkGain. In both, two of the bot's creatures can kill
// the attacker and live, and only one has lifelink: Wurmcoil Engine beside
// Felix Five-Boots at 15 life (seed 12690901, turn 8), and Betor,
// Ancestor's Voice beside Savage Ventmaw at 3 life (seed 12690306, turn
// 14). With the switch off the two blocks tie and the first-listed one is
// taken.
func TestLifelinkBlockerPositions9600(t *testing.T) {
	for _, id := range []string{"judged-d3a6baa7-1393-s0", "judged-0b72a75e-2271-s1"} {
		check7652(t, issue7652Position(t, id), func(c *heuristic.Config) { c.BlockLifelinkGain = false })
	}
}
