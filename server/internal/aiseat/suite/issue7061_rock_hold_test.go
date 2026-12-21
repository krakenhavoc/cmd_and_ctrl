package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestRockBeforeTheHeldNullifier pins #7061's Config.RockBeforeAnyHold
// on judged17's `judged-306ddbea-988-s0`: the bot held Ulamog's
// Nullifier for an opponent's turn and passed its main phase with
// Talisman of Indulgence in a hand under its maximum size. The Talisman
// costs two and adds one back, so the six sources left still pay the
// Nullifier: with the switch the rock is cast first, and without it the
// hold's pass stands.
func TestRockBeforeTheHeldNullifier(t *testing.T) {
	all, err := Load(strengthDir)
	if err != nil {
		t.Fatal(err)
	}
	var positions []Position
	for _, p := range all {
		if p.ID == "judged-306ddbea-988-s0" {
			positions = append(positions, p)
		}
	}
	if len(positions) != 1 {
		t.Fatalf("found %d judged-306ddbea-988-s0 positions in %s", len(positions), strengthDir)
	}
	cur, err := tiers.New(tiers.Heuristic, tiers.Options{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, r := range Run(ctx, positions, cur, RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q; Talisman of Indulgence before the hold is the move", r.ID, r.Label)
		}
	}
	cfg := heuristic.DefaultConfig()
	cfg.RockBeforeAnyHold = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with RockBeforeAnyHold off the Talisman is still cast; the switch is not what fixes it", r.ID)
		}
	}
}
