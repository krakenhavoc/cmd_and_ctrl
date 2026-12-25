package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestWhiptongueSparesTheBallista8100 is judged72's Whiptongue Hydra
// window (judged-a8b4e0d2-966-s3, seed 7272104): the Hydra on the stack
// destroys only the creatures with flying, and the bot's Walking Ballista
// has none. The frozen view's Hydra carries only_keyword "flying", as the
// server now sends it. Today's heuristic passes; with SweepOnlyKeyword off
// the sweep reads as Partial alone and the Ballista fires a counter at a
// face as dying anyway, as in the game.
func TestWhiptongueSparesTheBallista8100(t *testing.T) {
	const id = "judged-a8b4e0d2-966-s3"
	var pos Position
	for _, p := range loadStrength(t) {
		if p.ID == id {
			pos = p
		}
	}
	if pos.ID != id {
		t.Fatalf("%s is not in %s", id, strengthDir)
	}
	ctx := context.Background()
	for _, r := range Run(ctx, []Position{pos}, heuristic.New(), RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("today's heuristic chose %q (%s)", r.Label, r.Reason)
		}
	}
	cfg := heuristic.DefaultConfig()
	cfg.SweepOnlyKeyword = false
	for _, r := range Run(ctx, []Position{pos}, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Error("with SweepOnlyKeyword off it still agrees; the switch is not what fixes it")
		}
	}
}
