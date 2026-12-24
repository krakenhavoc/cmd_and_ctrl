package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestEarlyCasts pins #6655's switches to the positions each fixes: each
// passes today and fails with its switch off. Mass Mutiny's
// (judged-143c9467-610-s0) is fixed by its declaration under
// Config.PriceThreatens (#7025).
func TestEarlyCasts(t *testing.T) {
	byID := map[string]Position{}
	for _, p := range loadStrength(t) {
		byID[p.ID] = p
	}
	ctx := context.Background()
	for _, tc := range []struct {
		id  string
		off func(*heuristic.Config)
	}{
		{"judged-9ee8978a-780-s1", func(c *heuristic.Config) { c.ChargeIdleEnters = false }},
		{"judged-2eb709a2-589-s1", func(c *heuristic.Config) { c.ChargeIdleEnters = false }},
		{"judged-0a82d23b-266-s3", func(c *heuristic.Config) { c.PriceCountedTreasures = false }},
		{"judged-344461ff-435-s3", func(c *heuristic.Config) { c.RampFirstMinor = false }},
		{"judged-143c9467-610-s0", func(c *heuristic.Config) { c.PriceThreatens = false }},
	} {
		p, ok := byID[tc.id]
		if !ok {
			t.Fatalf("no position %s in %s", tc.id, strengthDir)
		}
		if r := Run(ctx, []Position{p}, heuristic.New(), RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
		}
		cfg := heuristic.DefaultConfig()
		tc.off(&cfg)
		if r := Run(ctx, []Position{p}, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]; r.Outcome == OutcomeAgree {
			t.Errorf("%s: with the switch off it still agrees (%q); it is not what fixes it", r.ID, r.Label)
		}
	}
}
