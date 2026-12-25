package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestUpkeepWaitsPastTheGoadEnds8147 is judged75's Laser Screwdriver
// window (judged-6071f30e-1552-s0, seed 7575306): in its own upkeep, with
// only two of its own "goad — the goad ends" triggers on the stack, the
// bot paid {3} to goad and the main phase could not cast Gisela. Today's
// heuristic waits for the main phase; with WaitPastGoadEnds off it reads
// the trigger's listed creatures as targets and goads, as in the game.
func TestUpkeepWaitsPastTheGoadEnds8147(t *testing.T) {
	const id = "judged-6071f30e-1552-s0"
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
	cfg.WaitPastGoadEnds = false
	for _, r := range Run(ctx, []Position{pos}, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Error("with WaitPastGoadEnds off it still agrees; the switch is not what fixes it")
		}
	}
}
