package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestBlocks7139Positions pins #7139 on judged24's two windows:
// Mirko blocks the Archmage so Tezzeret stays on 1, and Lotus Cobra
// chumps the deathtouch Elas il-Kor so Lord Windgrace stays on 2
// (Config.BlockKeepsWalkerAlive). Each is missed with the switch off.
func TestBlocks7139Positions(t *testing.T) {
	all, err := Load(strengthDir)
	if err != nil {
		t.Fatal(err)
	}
	off := map[string]func(*heuristic.Config){
		"judged-ff83211e-1056-s1": func(c *heuristic.Config) { c.BlockKeepsWalkerAlive = false },
		"judged-e9b379f8-716-s2":  func(c *heuristic.Config) { c.BlockKeepsWalkerAlive = false },
	}
	var positions []Position
	for _, p := range all {
		if _, ok := off[p.ID]; ok {
			positions = append(positions, p)
		}
	}
	if len(positions) != len(off) {
		t.Fatalf("found %d of the %d #7142 positions in %s", len(positions), len(off), strengthDir)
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
	for _, p := range positions {
		cfg := heuristic.DefaultConfig()
		off[p.ID](&cfg)
		for _, r := range Run(ctx, []Position{p}, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
			if r.Outcome == OutcomeAgree {
				t.Errorf("%s: passes with its switch off; the switch is not what fixes it", r.ID)
			}
		}
	}
}
