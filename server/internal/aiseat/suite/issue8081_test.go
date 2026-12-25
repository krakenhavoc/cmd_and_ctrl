package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestBot87UntapperSwapPosition pins bot87's pair of Kiora's Followers
// (#8081): untapping the other Follower nets nothing, so the bot passes
// or untaps a land instead of starting the swap that never ended on seed
// 8710003 (missed with Config.UntapSwapIsIdle off).
func TestBot87UntapperSwapPosition(t *testing.T) {
	const id = "judged-f16dc660-507-s0"
	var positions []Position
	for _, p := range loadStrength(t) {
		if p.ID == id {
			positions = append(positions, p)
		}
	}
	if len(positions) != 1 {
		t.Fatalf("found %d copies of %s in %s", len(positions), id, strengthDir)
	}
	cur, err := tiers.New(tiers.Heuristic, tiers.Options{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, r := range Run(ctx, positions, cur, RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
		}
	}
	cfg := heuristic.DefaultConfig()
	cfg.UntapSwapIsIdle = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: passes with UntapSwapIsIdle off; the switch is not what fixes it", r.ID)
		}
	}
}
