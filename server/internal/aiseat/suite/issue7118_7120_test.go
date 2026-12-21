package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestJudged18Fixes pins four judged18 windows (#3615) that today's
// heuristic answers as the expert did, each with the Config switch that
// fixes it: with the switch off it answers as it did in the game.
//
//   - judged-d7889e01-582-s2 and judged-ca6e3e44-1515-s3 (#7118):
//     Coercive Recruiter steals Atraxa, not Yawgmoth, and hastes the
//     sick Raging Regisaur or itself, not the ready Regal Behemoth
//     (Config.PriceThreatenPicks).
//   - judged-93eb2719-710-s0 (#7119): Pantlaza's discover puts March of
//     the Canonized into hand rather than casting it at X = 0
//     (Config.DiscoverHoldsXSpells).
//   - judged-0066d9fe-1424-s3 (#7120): Mikaeus taps for a counter on
//     each other creature in an opponent's last main phase
//     (Config.FreeRowsBeforeUntap).
func TestJudged18Fixes(t *testing.T) {
	cases := []struct {
		id  string
		off func(*heuristic.Config)
	}{
		{"judged-d7889e01-582-s2", func(c *heuristic.Config) { c.PriceThreatenPicks = false }},
		{"judged-ca6e3e44-1515-s3", func(c *heuristic.Config) { c.PriceThreatenPicks = false }},
		{"judged-93eb2719-710-s0", func(c *heuristic.Config) { c.DiscoverHoldsXSpells = false }},
		{"judged-0066d9fe-1424-s3", func(c *heuristic.Config) { c.FreeRowsBeforeUntap = false }},
	}
	cur, err := tiers.New(tiers.Heuristic, tiers.Options{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, tc := range cases {
		t.Run(tc.id, func(t *testing.T) {
			positions := loadIDs(t, tc.id)
			if len(positions) != 1 {
				t.Fatalf("want position %s, loaded %d", tc.id, len(positions))
			}
			for _, r := range Run(ctx, positions, cur, RunOptions{}).Results {
				if r.Outcome != OutcomeAgree {
					t.Errorf("today's heuristic chose %q (%s)", r.Label, r.Reason)
				}
			}
			cfg := heuristic.DefaultConfig()
			tc.off(&cfg)
			for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
				if r.Outcome == OutcomeAgree {
					t.Errorf("with the switch off it still agrees (%q); the switch is not what fixes it", r.Label)
				}
			}
		})
	}
}
