package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestSpareLandAndShocklandWindows replays the two judged windows of #6765
// that needed Config.CashSpareDrawLands (Silent Clearing over a Plains) and
// PainlessLandBeforeShock with LandTwoTurnsOneMana (a Forest over Overgrown
// Tomb): each is answered as judged, and missed with a switch it needs off.
func TestSpareLandAndShocklandWindows(t *testing.T) {
	for _, c := range []struct {
		id, name string
		off      func(*heuristic.Config)
	}{
		{"judged-de3d513d-1016-s1", "CashSpareDrawLands", func(c *heuristic.Config) { c.CashSpareDrawLands = false }},
		{"judged-f2bf9f24-564-s2", "PainlessLandBeforeShock", func(c *heuristic.Config) { c.PainlessLandBeforeShock = false }},
		{"judged-f2bf9f24-564-s2", "LandTwoTurnsOneMana", func(c *heuristic.Config) { c.LandTwoTurnsOneMana = false }},
	} {
		pos := loadIDs(t, c.id)
		run := func(cfg heuristic.Config) Result {
			return Run(context.Background(), pos, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]
		}
		if r := run(heuristic.DefaultConfig()); r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q (%s)", c.id, r.Label, r.Reason)
		}
		cfg := heuristic.DefaultConfig()
		c.off(&cfg)
		if r := run(cfg); r.Outcome == OutcomeAgree {
			t.Errorf("%s: still agrees with %s off; the switch is not what fixes it", c.id, c.name)
		}
	}
}
