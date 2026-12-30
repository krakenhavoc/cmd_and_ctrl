package suite

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestRemovalLetGoForAStackItemKeepsItsPick9038 pins the response (seed
// 24600102, turn 11): Path to Exile let go at Body of Knowledge, which a
// kicked Inscription of Abundance has fight the bot's Angelic Aberration,
// was moved to another seat's Sanguinary Priest (Config.BestPickKeepsResponse).
func TestRemovalLetGoForAStackItemKeepsItsPick9038(t *testing.T) {
	check7652(t, issue7652Position(t, "removal-timing-975d1fb8-2272-s3"), func(c *heuristic.Config) { c.BestPickKeepsResponse = false })
}
