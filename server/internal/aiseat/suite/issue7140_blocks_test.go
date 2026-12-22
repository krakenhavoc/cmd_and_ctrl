package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestBlocks7140Positions pins #7140 on its two hand-built positions:
// Veyran, not Kessig, chumps Adeline so the 1/3s hold the Humans, and
// the Wurm and a Soldier token, not Trostani, take The Lord of Pain
// (Config.BlockSpendsCheapest). Each is missed with the switch off.
func TestBlocks7140Positions(t *testing.T) {
	all, err := Load(strengthDir)
	if err != nil {
		t.Fatal(err)
	}
	off := map[string]func(*heuristic.Config){
		"blocks2-spend-adeline-s0":     func(c *heuristic.Config) { c.BlockSpendsCheapest = false },
		"blocks2-spend-menace-pair-s0": func(c *heuristic.Config) { c.BlockSpendsCheapest = false },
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
