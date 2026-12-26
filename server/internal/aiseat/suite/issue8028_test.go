package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestBot80OpposingFlickerPositions pins bot80's flickers of opponents'
// permanents (#8028). Roon of the Hidden Realm's row now declares that
// its pick comes back at the end step, so it takes an opposing token,
// which never comes back, over Butcher of Malakir; and it leaves an
// opposing Avenger of Zendikar alone, whose enters trigger would fire
// again for its owner (Config.FlickerSparesEntersPicks; missed with the
// switch off).
func TestBot80OpposingFlickerPositions(t *testing.T) {
	all := loadStrength(t)
	off := map[string]func(*heuristic.Config){
		// #8116's CountLastOpponentOnce also leaves the Avenger alone
		// heads-up, so it is off with the switch.
		"judged-499f2075-2114-s3": func(c *heuristic.Config) {
			c.FlickerSparesEntersPicks = false
			c.CountLastOpponentOnce = false
		},
		"judged-0f29d021-2014-s2": nil,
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
		if off[p.ID] == nil {
			continue
		}
		cfg := heuristic.DefaultConfig()
		off[p.ID](&cfg)
		for _, r := range Run(ctx, []Position{p}, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
			if r.Outcome == OutcomeAgree {
				t.Errorf("%s: passes with its switch off; the switch is not what fixes it", r.ID)
			}
		}
	}
}
