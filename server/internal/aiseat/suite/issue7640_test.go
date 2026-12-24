package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestHomeWorth7640Positions pins #7640's positions, each missed with its
// switch off: Mist Dancer flies at the seat whose 75/75 trampler kills the
// bot whatever stays home, Bello attacks at 1 life with four creatures due
// back at two blockers (Config.DoomedKeepsNothing), and a Florian stolen
// until end of turn joins the swing (BorrowedCreaturesAttack). At 8 life
// Gemrazer goes at Krenko's controller, whose Goblins would burn the bot for
// 8 next turn and have to block instead (SwingAtLethalBurn).
func TestHomeWorth7640Positions(t *testing.T) {
	doomed := func(c *heuristic.Config) { c.DoomedKeepsNothing = false }
	off := map[string]func(*heuristic.Config){
		"judged-08fb7250-1353-s1": doomed,
		"judged-2705cc5a-2066-s1": doomed,
		"judged-ba69ea0d-1587-s3": func(c *heuristic.Config) { c.SwingAtLethalBurn = false },
		// #6724's MenaceNeedsTwo finds this kill too: both go off.
		"judged-7cf76a49-2062-s3": func(c *heuristic.Config) { c.BorrowedCreaturesAttack, c.MenaceNeedsTwo = false, false },
	}
	var positions []Position
	for _, p := range loadStrength(t) {
		if off[p.ID] != nil {
			positions = append(positions, p)
		}
	}
	if len(positions) != len(off) {
		t.Fatalf("found %d of the %d #7640 positions in %s", len(positions), len(off), strengthDir)
	}
	cur, err := tiers.New(tiers.Heuristic, tiers.Options{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, r := range Run(ctx, positions, cur, RunOptions{}).Results {
		t.Logf("%s: %q (%s)", r.ID, r.Label, r.Reason)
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
