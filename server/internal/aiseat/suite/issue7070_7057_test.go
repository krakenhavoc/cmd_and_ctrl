package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestRemovalPositionsFromData19And20 pins two lost-game windows from
// #3615's data rounds, each re-played on the develop it was found on, to
// the switch that fixes it:
//
//   - stack-sweep-86316ab8-1348-s0 (#7070, Config.PriceStackSweeps):
//     3-seat 56601 A round 13, data20 on ca9f29188. With its own Wrath of
//     God on the stack the bot cast Mortify at Benthic Anomaly, which the
//     Wrath destroys anyway, and left the pin's Doubling Season.
//   - resolution-life-49140958-818-s2 (#7057, Config.PriceResolutionLife):
//     3-seat 56709 A turn 20, data19 on 2908e671d. At 4 life the bot cast
//     Rapid Hybridization at Goldspan Dragon, and the 3/3 it gave the
//     opponent entered under Purphoros, God of the Forge for 2.
func TestRemovalPositionsFromData19And20(t *testing.T) {
	cases := map[string]func(*heuristic.Config){
		"stack-sweep-86316ab8-1348-s0":    func(c *heuristic.Config) { c.PriceStackSweeps = false },
		"resolution-life-49140958-818-s2": func(c *heuristic.Config) { c.PriceResolutionLife = false },
	}
	all, err := Load(strengthDir)
	if err != nil {
		t.Fatal(err)
	}
	cur, err := tiers.New(tiers.Heuristic, tiers.Options{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	found := 0
	for _, p := range all {
		off, ok := cases[p.ID]
		if !ok {
			continue
		}
		found++
		one := []Position{p}
		for _, r := range Run(ctx, one, cur, RunOptions{}).Results {
			if r.Outcome != OutcomeAgree {
				t.Errorf("%s: today's heuristic chose %q", r.ID, r.Label)
			}
		}
		cfg := heuristic.DefaultConfig()
		off(&cfg)
		for _, r := range Run(ctx, one, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
			if r.Outcome == OutcomeAgree {
				t.Errorf("%s: with its switch off it still agrees (%q); the switch is not what fixes it", r.ID, r.Label)
			}
		}
	}
	if found != len(cases) {
		t.Fatalf("found %d of the %d positions in %s", found, len(cases), strengthDir)
	}
}
