package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestWideSwingTakesTheCrown8267 is judged79's T3-13 (seed 7979303, seat
// 1, round 10): seven untapped 1/1 Soldiers against the monarch's two
// untapped blockers, a 13/13 and a 5/5. Five connect and take the crown.
// Today's heuristic sends the swing at the monarch
// (judged-8aa58d29-1699-s1); with WideSwingTakesCrown off it passes, as
// in the game.
func TestWideSwingTakesTheCrown8267(t *testing.T) {
	var pos Position
	for _, p := range loadStrength(t) {
		if p.ID == "judged-8aa58d29-1699-s1" {
			pos = p
		}
	}
	if pos.ID == "" {
		t.Fatalf("judged-8aa58d29-1699-s1 is not in %s", strengthDir)
	}
	ctx := context.Background()
	for _, r := range Run(ctx, []Position{pos}, heuristic.New(), RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("today's heuristic chose %q (%s), want an attack at heuristic0", r.Label, r.Reason)
		}
	}
	off := heuristic.DefaultConfig()
	off.WideSwingTakesCrown = false
	for _, r := range Run(ctx, []Position{pos}, heuristic.NewWithConfig(off), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("with WideSwingTakesCrown off it chose %q (%s), want the game's pass", r.Label, r.Reason)
		}
	}
}
