package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestBounceOffPositions pins #6795's bounce-off price
// (Config.AttackBounceOff, the owner's decision of 2026-12-21) on its
// three hand-built positions: a vigilant attack with no downside is
// sent, an attack whose trigger draws a card is sent, and one with
// neither stays home. With the switch off the first two are passed.
func TestBounceOffPositions(t *testing.T) {
	all, err := Load(strengthDir)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"bounce-off-vigilant-s0": true, "bounce-off-trigger-s0": true, "bounce-off-plain-s0": false}
	var positions []Position
	for _, p := range all {
		if _, ok := want[p.ID]; ok {
			positions = append(positions, p)
		}
	}
	if len(positions) != len(want) {
		t.Fatalf("found %d of the %d bounce-off positions in %s", len(positions), len(want), strengthDir)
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
	cfg.AttackBounceOff = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if attacks := want[r.ID]; attacks && r.Outcome == OutcomeAgree {
			t.Errorf("%s: with AttackBounceOff off the attack is still sent; the switch is not what fixes it", r.ID)
		}
	}
}
