package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestRemovalOpensTheCommanderHit pins Config.OpensCommanderTrack
// (#7715): Suspended Sentence at Aurelia, the only flier able to block
// Valgavoth, is cast with the switch and held without it.
func TestRemovalOpensTheCommanderHit(t *testing.T) {
	var positions []Position
	for _, p := range loadStrength(t) {
		if p.ID == "judged-d94f784c-1389-s0" {
			positions = append(positions, p)
		}
	}
	if len(positions) != 1 {
		t.Fatalf("found %d of the 1 position in %s", len(positions), strengthDir)
	}
	ctx := context.Background()
	for _, r := range Run(ctx, positions, heuristic.New(), RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q", r.ID, r.Label)
		}
	}
	cfg := heuristic.DefaultConfig()
	cfg.OpensCommanderTrack = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with the switch off it still agrees; it is not what fixes it", r.ID)
		}
	}
}
