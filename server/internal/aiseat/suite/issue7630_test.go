package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestJudged7630Positions pins #7630's two menace windows (Satoru, the
// Infiltrator and Rampaging Ferocidon, each at a seat with one creature
// able to block): both pass today and both are missed with
// Config.AttackReadsMenace off.
func TestJudged7630Positions(t *testing.T) {
	want := map[string]bool{"judged-65bdd81a-880-s0": true, "judged-09e6db9b-1754-s3": true}
	var positions []Position
	for _, p := range loadStrength(t) {
		if want[p.ID] {
			positions = append(positions, p)
		}
	}
	if len(positions) != len(want) {
		t.Fatalf("found %d of the %d #7630 positions in %s", len(positions), len(want), strengthDir)
	}
	for _, on := range []bool{true, false} {
		cfg := heuristic.DefaultConfig()
		cfg.AttackReadsMenace = on
		for _, r := range Run(context.Background(), positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
			if (r.Outcome == OutcomeAgree) != on {
				t.Errorf("AttackReadsMenace %v: %s chose %q (%s)", on, r.ID, r.Label, r.Reason)
			}
		}
	}
}
