package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestPhyrexianLife7495Position pins #7495 on a window from a real game:
// turn 1 at 40 life, one Island, Gitaxian Probe and Ascendant Spirit in
// hand. The bot pays 2 life for the Probe, so the Island casts the
// Spirit (Config.PlanPhyrexianLife). It is missed with the switch off.
func TestPhyrexianLife7495Position(t *testing.T) {
	const id = "phyrexian-life-a4907c67-14-s0"
	var positions []Position
	for _, p := range loadStrength(t) {
		if p.ID == id {
			positions = append(positions, p)
		}
	}
	if len(positions) != 1 {
		t.Fatalf("found %d of position %s in %s", len(positions), id, strengthDir)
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
	cfg.PlanPhyrexianLife = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: passes with PlanPhyrexianLife off; the switch is not what fixes it", r.ID)
		}
	}
}
