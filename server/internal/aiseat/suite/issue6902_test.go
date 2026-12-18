package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestXSpellWaitsForTheLandDrop pins #6902 (Config.LandBeforeX) on
// #3615's round-11 judged window judged-75853e3d-1466-s3: Jacked Rabbit
// was cast for X=7 with a Forest in hand (blc-peace-offering, seed
// 24505). The Forest first makes it X=8.
func TestXSpellWaitsForTheLandDrop(t *testing.T) {
	all, err := Load(strengthDir)
	if err != nil {
		t.Fatal(err)
	}
	var positions []Position
	for _, p := range all {
		if p.ID == "judged-75853e3d-1466-s3" {
			positions = append(positions, p)
		}
	}
	if len(positions) != 1 {
		t.Fatalf("found %d #6902 positions in %s; want 1", len(positions), strengthDir)
	}
	cur, err := tiers.New(tiers.Heuristic, tiers.Options{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, r := range Run(ctx, positions, cur, RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q; the Forest comes before the X spell", r.ID, r.Label)
		}
	}
	cfg := heuristic.DefaultConfig()
	cfg.LandBeforeX = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with LandBeforeX off the Forest is still played first; the switch is not what fixes it", r.ID)
		}
	}
}
