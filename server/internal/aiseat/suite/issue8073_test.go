package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestDamageDivisionKillsTheShrunkBlocker pins #8073
// (Config.DamageLordShrink): Tesak's 5 into Squirrel Sovereign and a
// 4/4 Squirrel Mob (seed 7070104, round 10) goes 2 to Sovereign and 3
// to Mob, which kills both once Sovereign's +1/+1 is gone. With the
// switch off the bot puts 4 on Mob and Sovereign lives.
func TestDamageDivisionKillsTheShrunkBlocker(t *testing.T) {
	const id = "judged-cbb8aa5a-1626-s1"
	var positions []Position
	for _, p := range loadStrength(t) {
		if p.ID == id {
			positions = append(positions, p)
		}
	}
	if len(positions) != 1 {
		t.Fatalf("%s is not in %s", id, strengthDir)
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
	cfg.DamageLordShrink = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with DamageLordShrink off it still agrees; the switch is not what fixes it", r.ID)
		}
	}
}
