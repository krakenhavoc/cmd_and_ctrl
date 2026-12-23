package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestEldraziConfluenceStackedShrinkPosition pins #7086's window, 54505
// seating A at T5: Eldrazi Confluence's three +3/-3s go on the 7/8
// Benthic Anomaly, which they kill together, and not over it and a 3/10
// token. It is missed with Config.StackShrinkPicks and PriceFlickers off.
func TestEldraziConfluenceStackedShrinkPosition(t *testing.T) {
	const id = "confluence-b901520d-679-s3"
	var positions []Position
	for _, p := range loadStrength(t) {
		if p.ID == id {
			positions = append(positions, p)
		}
	}
	if len(positions) != 1 {
		t.Fatalf("found %d positions named %s in %s, want 1", len(positions), id, strengthDir)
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
	cfg.StackShrinkPicks = false
	cfg.PriceFlickers = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: passes with StackShrinkPicks and PriceFlickers off (%q); the switches are not what fixes it", r.ID, r.Label)
		}
	}
}
