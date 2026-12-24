package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestInstantRemovalIsHeld pins #7608's windows to the switch that fixes
// each: Swords to Plowshares kept over a dead Fumigate at the cleanup's
// discard (Config.CleanupKeepsAnswer), and Infernal Grasp and Cyclonic
// Rift not spent on a 1/1's and a 2/1's attack at 40 life
// (Config.HoldThroughChip). DiscardKeepsAnswers (#7242) also fixes the
// first, so both arms are read without it.
func TestInstantRemovalIsHeld(t *testing.T) {
	for id, off := range map[string]func(*heuristic.Config){
		"judged-0ee102d6-911-s2": func(c *heuristic.Config) { c.CleanupKeepsAnswer = false },
		"judged-199558c5-208-s2": func(c *heuristic.Config) { c.HoldThroughChip = false },
		"judged-c8e108c7-284-s1": func(c *heuristic.Config) { c.HoldThroughChip = false },
	} {
		var positions []Position
		for _, p := range loadStrength(t) {
			if p.ID == id {
				positions = append(positions, p)
			}
		}
		if len(positions) != 1 {
			t.Fatalf("found %d positions named %s in %s, want 1", len(positions), id, strengthDir)
		}
		cur, err := tiers.New(tiers.Heuristic, tiers.Options{})
		if err != nil {
			t.Fatal(err)
		}
		ctx := context.Background()
		if r := Run(ctx, positions, cur, RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q", id, r.Label)
		}
		cfg := heuristic.DefaultConfig()
		cfg.DiscardKeepsAnswers = false
		if r := Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
			t.Errorf("%s: without DiscardKeepsAnswers the heuristic chose %q; the switch does not fix it alone", id, r.Label)
		}
		off(&cfg)
		if r := Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]; r.Outcome == OutcomeAgree {
			t.Errorf("%s: the switch is off and it still agrees; the switch is not what fixes it", id)
		}
	}
}
