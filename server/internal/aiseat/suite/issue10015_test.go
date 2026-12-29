package suite

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestCommanderTrackPosition10015 pins #10015's window, hand-built from
// cmdr_track_crack_test.go because develop's replay of judged131's seed
// 13110401 no longer reaches that board: at 9 commander damage from
// Stella Lee, Wild Card, Ulalek stays home to block her
// (Config.CrackBackCommanderTrack). It is missed with the switch off.
func TestCommanderTrackPosition10015(t *testing.T) {
	check7652(t, issue7652Position(t, "look32-cmdr-track-ulalek-s0"),
		func(c *heuristic.Config) { c.CrackBackCommanderTrack = false })
}
