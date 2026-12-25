package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestBlockerShieldsOthers8114 pins judged73's Whisperwood Elemental
// window (#8114): sacrificing it out of Yuma's block frees Yuma's damage
// onto Eternal Witness and two face-down 2/2s. It passes with
// Config.BlockerShieldsOthers and is missed with it off, when the
// blocker reads as dying anyway and its +0.20 clears the leftover bar.
func TestBlockerShieldsOthers8114(t *testing.T) {
	const id = "judged-b9ced725-1199-s3"
	var pos []Position
	for _, p := range loadStrength(t) {
		if p.ID == id {
			pos = append(pos, p)
		}
	}
	if len(pos) != 1 {
		t.Fatalf("%s not found in %s", id, strengthDir)
	}
	ctx := context.Background()
	on := heuristic.DefaultConfig()
	for _, r := range Run(ctx, pos, heuristic.NewWithConfig(on), RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
		}
	}
	off := heuristic.DefaultConfig()
	off.BlockerShieldsOthers = false
	for _, r := range Run(ctx, pos, heuristic.NewWithConfig(off), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: passes with BlockerShieldsOthers off; the switch is not what fixes it", r.ID)
		}
	}
}
