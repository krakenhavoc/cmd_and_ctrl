package tiers

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/rules"
)

// Layer A's hold-burn rule (#7533) is off for a heuristic whose Config
// would not hold the burn.
func TestHoldBurnFollowsTheHeuristicConfig(t *testing.T) {
	config := func(change func(*heuristic.Config)) *heuristic.Config {
		c := heuristic.DefaultConfig()
		change(&c)
		return &c
	}
	baseline := heuristic.BaselineConfig()
	for name, c := range map[string]struct {
		cfg *heuristic.Config
		off bool
	}{
		"no config":             {nil, false},
		"the default":           {config(func(*heuristic.Config) {}), false},
		"the baseline":          {&baseline, true},
		"removal is not held":   {config(func(c *heuristic.Config) { c.HoldInstantRemoval = false }), true},
		"damage is a flat pick": {config(func(c *heuristic.Config) { c.DamageByLethality = false }), true},
		"a low instant bar":     {config(func(c *heuristic.Config) { c.InstantThreshold = 1 }), true},
		"dear burn":             {config(func(c *heuristic.Config) { c.DamageToOpponent = 0.5 }), true},
		"a higher danger line":  {config(func(c *heuristic.Config) { c.Weights.DangerLife = 15 }), true},
	} {
		p, err := New(Heuristic, Options{Heuristic: c.cfg})
		if err != nil {
			t.Fatal(err)
		}
		if got := p.(*rules.Filter).Options.NoHoldBurn; got != c.off {
			t.Errorf("%s: NoHoldBurn %v, want %v", name, got, c.off)
		}
	}
}
