package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestActivationReturnsToken8069 pins judged71's Wonderscape Sage window
// (#8069): its return-a-land cost is offered once per land, and the
// Forest Dryad token it could return ceases to exist in a hand. It passes
// with Config.ActivationReturnsTokenCost and is missed with it off, when
// every return ties and the token is taken first.
func TestActivationReturnsToken8069(t *testing.T) {
	const id = "judged-04f858b8-954-s1"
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
	off.ActivationReturnsTokenCost = false
	for _, r := range Run(ctx, pos, heuristic.NewWithConfig(off), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: passes with ActivationReturnsTokenCost off; the switch is not what fixes it", r.ID)
		}
	}
}
