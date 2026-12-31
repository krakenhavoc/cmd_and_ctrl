package heuristic

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// salvage_bounce_internal_test.go pins Config.SalvageSkipsBounce
// (salvage_bounce.go): the window of seed 38720100 (curated table 1, turn
// 10, seq 2048). esper-control's Cyclonic Rift targets simic-ramp's
// attacking Craterhoof Behemoth, with Aetherize below it, and the bot
// holds Rapid Hybridization. The window's Harrow moves are left out, so it
// asks only the salvage question, as it did at the table.
func TestSalvageSkipsBounceKeepsTheCraterhoof(t *testing.T) {
	in := loadWindow(t, "10366-hybridization-under-rift")
	var keep []legal.Move
	for _, m := range in.Moves {
		if !strings.Contains(m.Label, "Harrow") {
			keep = append(keep, m)
		}
	}
	in.Moves = keep
	const hoof = "Cast Rapid Hybridization targeting Craterhoof Behemoth"
	if got := decideLabel(t, DefaultConfig(), in); strings.HasPrefix(got, "Cast Rapid Hybridization") {
		t.Errorf("chose %q, want no Hybridization at its own creature under a bounce", got)
	}
	off := DefaultConfig()
	off.SalvageSkipsBounce = false
	if got := decideLabel(t, off, in); got != hoof {
		t.Errorf("switch off: chose %q, want %q as at the table", got, hoof)
	}
}
