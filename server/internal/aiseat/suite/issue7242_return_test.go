package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestDiscardSeesReturnOnItsWindows: the windows #7242's
// Config.DiscardSeesReturn fixes miss again with it off
// (TestStrengthSuite holds them with it on).
func TestDiscardSeesReturnOnItsWindows(t *testing.T) {
	off := heuristic.DefaultConfig()
	off.DiscardSeesReturn = false
	windows := map[string]bool{
		"judged-7cfe592e-755-s0":  true, // Bloodghast over Aftermath Analyst
		"judged-acea2fa5-832-s0":  true, // Bloodghast over Abrade
		"judged-3f9daae6-1343-s3": true, // Master of Death over Whispering Snitch
	}
	seen := 0
	for _, p := range loadStrength(t) {
		if !windows[p.ID] {
			continue
		}
		seen++
		one := []Position{p}
		if r := Run(context.Background(), one, heuristic.New(), RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
		}
		if r := Run(context.Background(), one, heuristic.NewWithConfig(off), RunOptions{}).Results[0]; r.Outcome == OutcomeAgree {
			t.Errorf("%s agrees with its switch off too; the switch is not what fixes it", r.ID)
		} else {
			t.Logf("%s with it off: %q", r.ID, r.Label)
		}
	}
	if seen != len(windows) {
		t.Fatalf("found %d of %d positions in %s", seen, len(windows), strengthDir)
	}
}
