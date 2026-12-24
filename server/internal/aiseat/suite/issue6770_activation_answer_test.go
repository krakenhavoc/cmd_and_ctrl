package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestReclamationKeepsCounterpointsMana pins #6770's judged42 window
// (Config.ActivationsKeepAnswer): in an opponent's main phase, Phyrexian
// Reclamation's {1}{B} leaves Counterpoint and Confirm Suspicions dead for
// the next opponent's turn, and the end step before the bot's turn returns
// the same card. Without the switch the bot activates it at once.
func TestReclamationKeepsCounterpointsMana(t *testing.T) {
	var positions []Position
	for _, p := range loadStrength(t) {
		if p.ID == "judged-187c1d3e-1088-s1" {
			positions = append(positions, p)
		}
	}
	if len(positions) != 1 {
		t.Fatalf("found %d #6770 positions in %s", len(positions), strengthDir)
	}
	cur, err := tiers.New(tiers.Heuristic, tiers.Options{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, r := range Run(ctx, positions, cur, RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q", r.ID, r.Label)
		}
	}
	cfg := heuristic.DefaultConfig()
	cfg.ActivationsKeepAnswer = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with the switch off it still agrees; it is not what fixes it", r.ID)
		}
	}
}
