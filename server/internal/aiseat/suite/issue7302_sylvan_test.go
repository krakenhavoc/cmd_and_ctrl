package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestSylvanLibraryNamesTheForests pins #7302's window to
// Config.PriceSylvanPick: of Forest, Sol Ring and Forest drawn, the two
// Forests are named and Sol Ring is kept for nothing.
func TestSylvanLibraryNamesTheForests(t *testing.T) {
	const id = "judged-b373cc7d-1290-s1"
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
	if r := Run(ctx, positions, cur, RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
		t.Errorf("today's heuristic chose %q", r.Label)
	}
	cfg := heuristic.DefaultConfig()
	cfg.PriceSylvanPick = false
	if r := Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]; r.Outcome == OutcomeAgree {
		t.Error("the switch is off and it still agrees; the switch is not what fixes it")
	}
}
