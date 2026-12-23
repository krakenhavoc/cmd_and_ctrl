package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestBlocks7141EnginePosition pins #7141's attacker engine read on
// judged24's judged-6c71faf3-969-s2: Eternal Witness, its enter trigger
// spent, trades with the attacking Esper Sentinel, whose tax draw its
// controller would keep collecting (Config.BlockKillsYield). It is missed
// with the switch off.
func TestBlocks7141EnginePosition(t *testing.T) {
	const id = "judged-6c71faf3-969-s2"
	all := loadStrength(t)
	var positions []Position
	for _, p := range all {
		if p.ID == id {
			positions = append(positions, p)
		}
	}
	if len(positions) != 1 {
		t.Fatalf("found %d copies of %s in %s", len(positions), id, strengthDir)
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
	cfg.BlockKillsYield = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: passes with BlockKillsYield off; the switch is not what fixes it", r.ID)
		}
	}
}
