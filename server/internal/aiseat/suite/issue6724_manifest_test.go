package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestRealityShiftsManifestStillBlocks pins #6724's judged17 window
// (Config.KillCountsFaceDown): heuristic2 is on 2 behind Ms.
// Bumbleflower, its only blocker. Reality Shift exiles her but hands
// heuristic2 a face-down 2/2 that blocks Stella, so it is no kill; the
// bot casts Finale of Promise for X=5 recasting Mass Mutiny instead, as
// the judge did. The frozen view's Reality Shift carries its
// `returns: {face_down: 1}` declaration, as a live view does. Without
// the switch the kill search calls Reality Shift lethal and casts it.
func TestRealityShiftsManifestStillBlocks(t *testing.T) {
	all, err := Load(strengthDir)
	if err != nil {
		t.Fatal(err)
	}
	var positions []Position
	for _, p := range all {
		if p.ID == "judged-554ab998-1244-s0" {
			positions = append(positions, p)
		}
	}
	if len(positions) != 1 {
		t.Fatalf("found %d #6724 positions in %s", len(positions), strengthDir)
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
	cfg.KillCountsFaceDown = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with the switch off it still agrees; it is not what fixes it", r.ID)
		}
	}
}
