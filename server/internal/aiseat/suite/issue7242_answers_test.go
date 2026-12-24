package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestDiscardKeepsAnswersOnItsWindows: the windows #7242's
// Config.DiscardKeepsAnswers fixes miss again with it off
// (TestStrengthSuite holds them with it on). CleanupKeepsAnswer (#7608) also
// fixes 0ee102d6, so it is off in both arms: this switch fixes it alone.
func TestDiscardKeepsAnswersOnItsWindows(t *testing.T) {
	on := heuristic.DefaultConfig()
	on.CleanupKeepsAnswer = false
	off := on
	off.DiscardKeepsAnswers = false
	windows := map[string]bool{
		"judged-d085e272-341-s2": true, // High Priest of Penance over Elvish Healer
		"judged-0ee102d6-911-s2": true, // Swords to Plowshares held
	}
	seen := 0
	for _, p := range loadStrength(t) {
		if !windows[p.ID] {
			continue
		}
		seen++
		one := []Position{p}
		if r := Run(context.Background(), one, heuristic.NewWithConfig(on), RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
			t.Errorf("%s: with the switch on the heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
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
