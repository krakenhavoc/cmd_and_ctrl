package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestWizardClassKeepsRiotControlsMana pins #7083's own window, precon
// blc 54001 (first seating) turn 13, replayed on develop `4d39eb5f7`
// where data21 measured it: Riot Control is held up on exactly three
// untapped sources, and Wizard Class's {2}{U} level, a row with no
// stamped cost, would tap them. With Config.HoldUpChargesRows the bot
// passes; without it, it levels the Class, as it did in the game it lost.
func TestWizardClassKeepsRiotControlsMana(t *testing.T) {
	positions := loadIDs(t, "held-shield-294eda54-2063-s3")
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
	cfg.HoldUpChargesRows = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with HoldUpChargesRows off it still agrees; the switch is not what fixes it", r.ID)
		}
	}
}
