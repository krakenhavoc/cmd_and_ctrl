package suite

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestTheDiskWaitsOnTheBestBoard9043 is judged111's window (seed 11110307,
// round 7): Nevinyrral's Disk in an opponent's end step, with the bot's board
// the best at the table. Priced by halves it read as a gain
// (Config.ActivatedSweepNetsBoard).
func TestTheDiskWaitsOnTheBestBoard9043(t *testing.T) {
	check7652(t, issue7652Position(t, "sweep-d437feb1-1288-s0"), func(c *heuristic.Config) {
		// bot230-1's sweep prices (#8512) wait on this board too, so they
		// go off with the switch to show what it alone changes.
		c.ActivatedSweepNetsBoard, c.SweepCommanderRecast, c.WipeReserveThinsOnBoards = false, false, false
	})
}
