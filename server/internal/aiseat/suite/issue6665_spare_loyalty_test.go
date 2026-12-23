package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestAethersparkSpendsSpareLoyalty pins #6665 (Weights.SpareLoyalty): on 31
// loyalty, 20 past what its −10 needs, The Aetherspark draws two cards
// instead of taking the +1. The frozen view's −5 carries the draws the
// catalog now declares, as a live view does. With every counter at one
// price the +1 still wins.
func TestAethersparkSpendsSpareLoyalty(t *testing.T) {
	var positions []Position
	for _, p := range loadStrength(t) {
		if p.ID == "judged-cb835e6b-1380-s3" {
			positions = append(positions, p)
		}
	}
	if len(positions) != 1 {
		t.Fatalf("found %d #6665 positions in %s", len(positions), strengthDir)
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
	cfg.Weights.SpareLoyalty = 0
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with SpareLoyalty off it still agrees; the switch is not what fixes it", r.ID)
		}
	}
}
