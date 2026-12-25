package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestBot80FlickerPositions pins bot80's flicker windows (#8027, #8029),
// each to the switch that fixes it: Ephemerate or Cloudshift on the
// creature an opposing removal targets (Config.OwnFlickerSaves), and
// Ghostly Flicker's pick of the creature whose enters trigger it repeats
// (Config.OwnFlickerRepeatsEnters). Each passes, and each is missed with
// its switch off.
func TestBot80FlickerPositions(t *testing.T) {
	all := loadStrength(t)
	off := map[string]func(*heuristic.Config){
		"judged-616fe9a4-2403-s1": func(c *heuristic.Config) { c.OwnFlickerSaves = false },
		"judged-b3dfdd0e-1013-s3": func(c *heuristic.Config) { c.OwnFlickerSaves = false },
		"judged-c6b167a4-2372-s0": func(c *heuristic.Config) { c.OwnFlickerSaves = false },
		"judged-0f29d021-1349-s2": func(c *heuristic.Config) { c.OwnFlickerRepeatsEnters = false },
	}
	var positions []Position
	for _, p := range all {
		if _, ok := off[p.ID]; ok {
			positions = append(positions, p)
		}
	}
	if len(positions) != len(off) {
		t.Fatalf("found %d of the %d bot80 positions in %s", len(positions), len(off), strengthDir)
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
