package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestKillTurnOrder pins #6724's turn order around a kill to the
// positions each switch fixes, and fails with the switch off:
//   - Config.LandBeforeKill: judged-3472ab9b-1034-s0, the Forest before
//     Craterhoof Behemoth, so the mana creatures stay untapped to attack.
//
// Config.DevelopAfterKill's judged-1e740b5f-1581-s0 (Alexios swinging
// into a seat at 1 before a flashed-back Faithless Looting) left this
// list when its frozen view gained Alexios's control_passes_each_upkeep,
// as a live view sends it since #6924: the position then passes with
// the switch off too. The switch stays pinned by
// heuristic/develop_after_kill_test.go's TestSwingBeforeTheDryad.
func TestKillTurnOrder(t *testing.T) {
	all, err := Load(strengthDir)
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]Position{}
	for _, p := range all {
		byID[p.ID] = p
	}
	cur, err := tiers.New(tiers.Heuristic, tiers.Options{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, tc := range []struct {
		id  string
		off func(*heuristic.Config)
	}{
		{"judged-3472ab9b-1034-s0", func(c *heuristic.Config) { c.LandBeforeKill = false }},
	} {
		p, ok := byID[tc.id]
		if !ok {
			t.Fatalf("no position %s in %s", tc.id, strengthDir)
		}
		for _, r := range Run(ctx, []Position{p}, cur, RunOptions{}).Results {
			if r.Outcome != OutcomeAgree {
				t.Errorf("%s: today's heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
			}
		}
		cfg := heuristic.DefaultConfig()
		tc.off(&cfg)
		for _, r := range Run(ctx, []Position{p}, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
			if r.Outcome == OutcomeAgree {
				t.Errorf("%s: with the switch off it still agrees (%q); it is not what fixes it", r.ID, r.Label)
			}
		}
	}
}
