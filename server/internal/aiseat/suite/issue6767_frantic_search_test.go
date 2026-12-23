package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestFranticSearchGoesBeforeTheSpellItPaysFor pins #6767's
// Config.PlanLandRefunds on judged-baaf2a72-962-s3: with four mana,
// Frantic Search untaps the three lands that pay for it, so it goes ahead
// of the other cast. With the switch off the plan cannot pay for both and
// casts Reality Shift alone.
func TestFranticSearchGoesBeforeTheSpellItPaysFor(t *testing.T) {
	const id = "judged-baaf2a72-962-s3"
	var positions []Position
	for _, p := range loadStrength(t) {
		if p.ID == id {
			positions = append(positions, p)
		}
	}
	if len(positions) != 1 {
		t.Fatalf("found %d positions named %s in %s", len(positions), id, strengthDir)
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
	cfg.PlanLandRefunds = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with PlanLandRefunds off it still agrees; the switch is not what fixes it", r.ID)
		}
	}
}
