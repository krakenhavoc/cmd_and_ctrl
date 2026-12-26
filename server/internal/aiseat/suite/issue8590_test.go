package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestOpeningBottomKeepsAPlay8590 pins Config.OpeningBottomPlays (#8590,
// judged100) to its window: seed 10000101, three mulligans in, the bot
// put both three-drops on the bottom and kept three lands with Ripjaw
// Raptor and Hulking Raptor. It passes today and fails with the switch
// off.
func TestOpeningBottomKeepsAPlay8590(t *testing.T) {
	ps := loadIDs(t, "judged-27635127-8-s2")
	ctx := context.Background()
	if r := Run(ctx, ps, heuristic.New(), RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
		t.Errorf("%s: today's heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
	}
	cfg := heuristic.DefaultConfig()
	cfg.OpeningBottomPlays = false
	if r := Run(ctx, ps, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]; r.Outcome == OutcomeAgree {
		t.Errorf("%s: with OpeningBottomPlays off it still agrees (%q); the switch is not what fixes it", r.ID, r.Label)
	}
}
