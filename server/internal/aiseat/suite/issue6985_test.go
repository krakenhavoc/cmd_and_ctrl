package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// issue6985Positions are #6985's two runaway-leader windows, replayed
// from judged13 on develop 62c8ccc61: group-hug's Agitator Ant (seed
// 27604, turn 5) and orzhov-aristocrats' Fractal (seed 28102, turn 6),
// each sent at a trailing seat it could not finish while the leader's
// blockers could not kill it.
var issue6985Positions = map[string]bool{
	"runaway-leader-61e71761-471-s2": true,
	"runaway-leader-9cbd63c0-518-s2": true,
}

// TestRunawayLeaderPositions pins #6985 (Config.PressRunawayLeader):
// each position is answered with the switch on and missed without it.
func TestRunawayLeaderPositions(t *testing.T) {
	all, err := Load(strengthDir)
	if err != nil {
		t.Fatal(err)
	}
	var positions []Position
	for _, p := range all {
		if issue6985Positions[p.ID] {
			positions = append(positions, p)
		}
	}
	if len(positions) != len(issue6985Positions) {
		t.Fatalf("found %d of the %d #6985 positions in %s", len(positions), len(issue6985Positions), strengthDir)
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
	cfg.PressRunawayLeader = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with PressRunawayLeader off it still agrees; the switch is not what fixes it", r.ID)
		}
	}
}
