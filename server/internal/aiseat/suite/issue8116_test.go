package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestTheLastOpponentCountsOnce pins #8116's window, seed 9900300 round 9
// (bot99): heads-up at 33 life to 27, the bot cast Blasphemous Act into
// its own ten tokens because ScoreEval counted the last opponent's
// Strength 1.5 times (OpponentMean + OpponentMax, the same seat). With
// Config.CountLastOpponentOnce the bot develops instead; with it off it
// still wipes.
func TestTheLastOpponentCountsOnce(t *testing.T) {
	const id = "judged-250e3fda-1518-s3"
	var positions []Position
	for _, p := range loadStrength(t) {
		if p.ID == id {
			positions = append(positions, p)
		}
	}
	if len(positions) != 1 {
		t.Fatalf("found no %s in %s", id, strengthDir)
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
	cfg.CountLastOpponentOnce = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Label != "Cast Blasphemous Act" {
			t.Errorf("%s: with CountLastOpponentOnce off the bot chose %q (%s); the window no longer shows the wipe", r.ID, r.Label, r.Reason)
		}
	}
}
