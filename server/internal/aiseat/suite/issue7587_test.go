package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestAnswerWaits7587Position pins #7587 on its judged50 window: Steelbane
// Hydra's {2}{G} destroy waits while the bot's own Wickerbough Elder, with
// the same ability for {G}, is on the stack.
func TestAnswerWaits7587Position(t *testing.T) {
	var positions []Position
	for _, p := range loadStrength(t) {
		if p.ID == "judged-79629853-1774-s2" {
			positions = append(positions, p)
		}
	}
	if len(positions) != 1 {
		t.Fatalf("found %d of the 1 #7587 position in %s", len(positions), strengthDir)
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
	cfg.AnswerWaitsForOwnCopy = false
	// #8350's ActivationWaitsForOwnPermanent holds the Hydra under the
	// Elder spell too; off, so the switch tested here is the only one.
	cfg.ActivationWaitsForOwnPermanent = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: passes with AnswerWaitsForOwnCopy off; the switch is not what fixes it", r.ID)
		}
	}
}
