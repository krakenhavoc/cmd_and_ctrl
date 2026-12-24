package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestFaceDownFlip7585Position pins #7585 on its judged50 window: with three
// lands open Ainok Survivalist is cast face down, keeping its
// turned-face-up trigger, and not face up for {1}{G}. The frozen view was
// captured before the server sent turned_up_targets, so the field was
// added to it: the three artifacts and enchantments its opponents control.
func TestFaceDownFlip7585Position(t *testing.T) {
	var positions []Position
	for _, p := range loadStrength(t) {
		if p.ID == "judged-3ded498a-440-s2" {
			positions = append(positions, p)
		}
	}
	if len(positions) != 1 {
		t.Fatalf("found %d of the 1 #7585 position in %s", len(positions), strengthDir)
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
	cfg.FaceDownKeepsFlip = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: passes with FaceDownKeepsFlip off; the switch is not what fixes it", r.ID)
		}
	}
}
