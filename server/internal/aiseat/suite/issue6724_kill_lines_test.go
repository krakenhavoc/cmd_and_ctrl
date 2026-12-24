package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestKillLinesAndSturdyRaces pins #6724's last windows, each to the
// switch that fixes it:
//   - judged-6f25a146-1963-s3: Echoing Assault gives eight Rabbits
//     menace, 7 past four blockers at a seat on 7. It needs the grant and
//     the two blockers menace takes.
//   - judged-1dffd6a4-1826-s2: Archetype of Imagination, 22 in the air.
//   - judged-7cf76a49-2062-s3: Pantlaza's menace takes both blockers or
//     neither, and the rest are 10 at a seat on 10.
//   - judged-3d14927d-942-s1: Overrun makes ten poison.
//   - judged-6574b032-1382-s1: the race at the seat on 12.
//   - judged-70a39372-2341-s3: the last opponent before Tezzeret.
func TestKillLinesAndSturdyRaces(t *testing.T) {
	byID := map[string]Position{}
	for _, p := range loadStrength(t) {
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
		{"judged-6f25a146-1963-s3", func(c *heuristic.Config) { c.KillCountsStandingGrants = false }},
		{"judged-6f25a146-1963-s3", func(c *heuristic.Config) { c.MenaceNeedsTwo = false }},
		{"judged-1dffd6a4-1826-s2", func(c *heuristic.Config) { c.KillCountsStandingGrants = false }},
		{"judged-7cf76a49-2062-s3", func(c *heuristic.Config) { c.MenaceNeedsTwo = false }},
		{"judged-3d14927d-942-s1", func(c *heuristic.Config) { c.KillLineTracks = false }},
		{"judged-6574b032-1382-s1", func(c *heuristic.Config) { c.RaceSturdySeat = false }},
		{"judged-70a39372-2341-s3", func(c *heuristic.Config) { c.RaceBeforeUltimate = false }},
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
