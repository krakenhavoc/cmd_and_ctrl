package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestJudged7274Positions pins #7274's three judged27 windows, each to the
// switch that fixes it: Wayta's fight between the bot's own Pantlaza and
// Wayta (Config.FightRowsHarmOwn), Eldrazi Confluence's three flickers at
// the bot's own tapped Endbringer (Config.OwnFlickersPriced), and Boros
// Reckoner's first strike in main 2 once Seal of Cleansing keeps the
// Signet (Config.IdleKeywordGrants). Each passes, and each is missed with
// its switch off.
func TestJudged7274Positions(t *testing.T) {
	all, err := Load(strengthDir)
	if err != nil {
		t.Fatal(err)
	}
	off := map[string]func(*heuristic.Config){
		"judged-c55638c9-1273-s1": func(c *heuristic.Config) { c.FightRowsHarmOwn = false },
		"judged-91a9b25e-1500-s2": func(c *heuristic.Config) { c.OwnFlickersPriced = false },
		"judged-224d5b5e-877-s1":  func(c *heuristic.Config) { c.IdleKeywordGrants = false },
	}
	var positions []Position
	for _, p := range all {
		if _, ok := off[p.ID]; ok {
			positions = append(positions, p)
		}
	}
	if len(positions) != len(off) {
		t.Fatalf("found %d of the %d #7274 positions in %s", len(positions), len(off), strengthDir)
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
