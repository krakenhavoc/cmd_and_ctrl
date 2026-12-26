package suite

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestLifelinkAttackerLeavesHome8478 pins judged93's Archangel of Thune
// window (#8478): at 13 life, with no flier or reach at two seats, the
// bot sends the lifelink flier, whose hit gains 4 life before any
// crack-back. It passes with Config.KeepCountsLifelink and passed the
// whole attack with it off.
func TestLifelinkAttackerLeavesHome8478(t *testing.T) {
	check7652(t, issue7652Position(t, "judged-c2fb9c43-1406-s1"), func(c *heuristic.Config) { c.KeepCountsLifelink = false })
}
