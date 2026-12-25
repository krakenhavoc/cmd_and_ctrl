package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestTutorPicks7411Positions pins #7411's three judged38 windows, each
// with the switch that fixes it: Diabolic Tutor takes Exsanguinate (seed
// 1382003), Transmute takes Mana Drain (seed 1380902), and Dragonlord Ojutai
// takes Swords to Plowshares (seed 1381010). Ojutai's is here twice:
// judged-07d9ad78-896-s1 predates the purpose on a look's options and was
// given today's (#7623), and judged-aa358c33-896-s1 is its recapture.
func TestTutorPicks7411Positions(t *testing.T) {
	board := func(c *heuristic.Config) { c.TutorReadsBoard = false }
	off := map[string][]func(*heuristic.Config){
		"judged-2e1b3885-3335-s0": {board},
		"judged-152dd73e-834-s2":  {board},
		"judged-07d9ad78-896-s1":  {board, func(c *heuristic.Config) { c.ReadLookPurposes = false }},
		"judged-aa358c33-896-s1":  {board, func(c *heuristic.Config) { c.ReadLookPurposes = false }},
	}
	var positions []Position
	for _, p := range loadStrength(t) {
		if off[p.ID] != nil {
			positions = append(positions, p)
		}
	}
	if len(positions) != len(off) {
		t.Fatalf("found %d of %d #7411 positions in %s", len(positions), len(off), strengthDir)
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
		for i, sw := range off[p.ID] {
			cfg := heuristic.DefaultConfig()
			sw(&cfg)
			for _, r := range Run(ctx, []Position{p}, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
				if r.Outcome == OutcomeAgree {
					t.Errorf("%s: with its switch %d off it still agrees; the switch is not what fixes it", r.ID, i)
				}
			}
		}
	}
}

// TestHideawayPicks7411Position is judged39's Evercoat Ursine window (seed
// 7390510). It predates the purpose and rows on a look's options, so #7623
// gave its frozen view what the server sends for the three cards today. The
// bot, far ahead on board, hides Scrawling Crawler, not the Oversimplify that
// would exile its own creatures.
func TestHideawayPicks7411Position(t *testing.T) {
	p := loadIDs(t, "judged-b99ff3f4-1464-s2")
	for _, on := range []bool{true, false} {
		cfg := heuristic.DefaultConfig()
		cfg.ReadLookPurposes = on
		r := Run(context.Background(), p, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]
		if (r.Outcome == OutcomeAgree) != on {
			t.Errorf("ReadLookPurposes %v: chose %q (%s)", on, r.Label, r.Reason)
		}
	}
}
