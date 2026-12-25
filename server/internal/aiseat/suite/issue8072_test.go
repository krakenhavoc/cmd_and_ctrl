package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestBot87OwnLegendCopyPositions pins bot87's token copies of the bot's
// own legend (#8072). Rionya, Fire Dancer's "tokens that are copies of"
// now reads as a token-copy pick, so it copies a Beast over the commander
// Riku (missed with Config.PriceTokenCopyPicks off). Electroduplicate's
// cast is pinned in the heuristic package (copy_own_legend_test.go).
func TestBot87OwnLegendCopyPositions(t *testing.T) {
	all := loadStrength(t)
	off := map[string]func(*heuristic.Config){
		"judged-74b47ae5-1269-s1": func(c *heuristic.Config) { c.PriceTokenCopyPicks = false },
	}
	var positions []Position
	for _, p := range all {
		if _, ok := off[p.ID]; ok {
			positions = append(positions, p)
		}
	}
	if len(positions) != len(off) {
		t.Fatalf("found %d of the %d bot87 positions in %s", len(positions), len(off), strengthDir)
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
