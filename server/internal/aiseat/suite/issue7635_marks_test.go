package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestTurnedUpCountersAndMarks7635Positions pins #7635's last two windows,
// each to the switch that fixes it. Both frozen views predate the catalog's
// declaration, so what a live view now sends for the card was added: Hooded
// Hydra's turned_face_up counters and turn_up_cost, and the lasting harm on
// Bounty Board's row.
func TestTurnedUpCountersAndMarks7635Positions(t *testing.T) {
	off := map[string]func(*heuristic.Config){
		"judged-ac717378-377-s2": func(c *heuristic.Config) { c.PriceTurnedUpCounters = false },
		"judged-b62ff169-441-s2": func(c *heuristic.Config) { c.PriceLastingMarks = false },
	}
	cur, err := tiers.New(tiers.Heuristic, tiers.Options{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	found := 0
	for _, p := range loadStrength(t) {
		disable := off[p.ID]
		if disable == nil {
			continue
		}
		found++
		for _, r := range Run(ctx, []Position{p}, cur, RunOptions{}).Results {
			if r.Outcome != OutcomeAgree {
				t.Errorf("%s: today's heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
			}
		}
		cfg := heuristic.DefaultConfig()
		disable(&cfg)
		for _, r := range Run(ctx, []Position{p}, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
			if r.Outcome == OutcomeAgree {
				t.Errorf("%s: passes with its switch off; the switch is not what fixes it", r.ID)
			}
		}
	}
	if found != len(off) {
		t.Fatalf("found %d of the %d #7635 positions in %s", found, len(off), strengthDir)
	}
}
