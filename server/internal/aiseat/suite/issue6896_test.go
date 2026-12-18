package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestNoTriggerAtAWardItCannotPay pins #6896 (Config.PriceUnpaidWard):
// Nelly Borca's suspect with every land tapped goes at Morska, not at
// Watcher of Hours (ward {3}). Off, it goes at the Watcher.
func TestNoTriggerAtAWardItCannotPay(t *testing.T) {
	all, err := Load(strengthDir)
	if err != nil {
		t.Fatal(err)
	}
	var positions []Position
	for _, p := range all {
		if p.ID == "judged-9e8d50de-1102-s3" {
			positions = append(positions, p)
		}
	}
	if len(positions) != 1 {
		t.Fatalf("judged-9e8d50de-1102-s3 is not in %s", strengthDir)
	}
	cur, err := tiers.New(tiers.Heuristic, tiers.Options{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, r := range Run(ctx, positions, cur, RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q", r.ID, r.Label)
		}
	}
	cfg := heuristic.DefaultConfig()
	cfg.PriceUnpaidWard = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with PriceUnpaidWard off it still agrees; the switch is not what fixes it", r.ID)
		}
	}
}
