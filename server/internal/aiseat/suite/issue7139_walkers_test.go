package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestBlocks7139Positions pins #7139: a block that keeps the bot's
// planeswalker alive is made, and its only keeper is not spent elsewhere
// (Config.BlockKeepsWalkerAlive). Each is missed with its switch off;
// blocks1-keep-windgrace-s0 is Config.BlockSavesWalkers' own case.
// judged-ff83211e-1056-s1's block is also a free one (Mirko 1/3 survives
// Archmage 2/2), which Config.BlockFreeSurvivors (#7235) makes on its
// own, so that position turns both off.
func TestBlocks7139Positions(t *testing.T) {
	all := loadStrength(t)
	alive := func(c *heuristic.Config) { c.BlockKeepsWalkerAlive = false }
	off := map[string]func(*heuristic.Config){
		"judged-ff83211e-1056-s1": func(c *heuristic.Config) {
			c.BlockKeepsWalkerAlive = false
			c.BlockFreeSurvivors = false
		},
		"judged-e9b379f8-716-s2":    alive,
		"blocks1-keep-sorin-s0":     alive,
		"blocks1-keep-windgrace-s0": func(c *heuristic.Config) { c.BlockSavesWalkers = false },
	}
	var positions []Position
	for _, p := range all {
		if _, ok := off[p.ID]; ok {
			positions = append(positions, p)
		}
	}
	if len(positions) != len(off) {
		t.Fatalf("found %d of the %d #7139 positions in %s", len(positions), len(off), strengthDir)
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
