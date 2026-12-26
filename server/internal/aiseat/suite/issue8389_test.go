package suite

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestConvertTreasureCast8389 pins judged85's Currency Converter window
// (#8389): with two lands open and Tireless Tracker in hand, the free
// tap's Treasure for the exiled Island is taken over the {2} loot. It
// passes with Config.ConvertTreasureCompletesCast and is missed with it
// off.
func TestConvertTreasureCast8389(t *testing.T) {
	check7652(t, issue7652Position(t, "judged-764809a5-1251-s2"), func(c *heuristic.Config) { c.ConvertTreasureCompletesCast = false })
}
