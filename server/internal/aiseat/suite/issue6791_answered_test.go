package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestDranaStaysHomeWhenTeferiAnswersTheOtherFlier pins #6791
// (Config.CrackBackAnswered) on judged36's judged-88a151a3-1431-s2: at 16
// commander damage from an 8/8 flying Atraxa, Drana left one untapped
// flier, and Atraxa's controller has a Teferi that phases it out before
// it attacks.
func TestDranaStaysHomeWhenTeferiAnswersTheOtherFlier(t *testing.T) {
	var positions []Position
	for _, p := range loadStrength(t) {
		if p.ID == "judged-88a151a3-1431-s2" {
			positions = append(positions, p)
		}
	}
	if len(positions) != 1 {
		t.Fatalf("found %d positions; want 1", len(positions))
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
	cfg.CrackBackAnswered = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with CrackBackAnswered off the bot still agrees; the switch is not what fixes it", r.ID)
		}
	}
}
