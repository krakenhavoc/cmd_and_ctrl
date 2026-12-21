package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestDeadAnywaySwings pins Config.DeadAnywayAttacks (#6724, #6791) to
// the two judged positions it fixes, and fails with the switch off:
//   - judged-127a9d40-2445-s0: Kynaios and Tiro at 7 life against the
//     last opponent on 1, whose 7/7 land, Atraxa and 3/2 kill the bot
//     next turn whichever one Kynaios blocks.
//   - judged-74ce2d84-1903-s1: Hakbal at 11 life against 14 flying
//     power and no flier at home, the last opponent on 4.
func TestDeadAnywaySwings(t *testing.T) {
	all, err := Load(strengthDir)
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]Position{}
	for _, p := range all {
		byID[p.ID] = p
	}
	cur, err := tiers.New(tiers.Heuristic, tiers.Options{})
	if err != nil {
		t.Fatal(err)
	}
	off := heuristic.DefaultConfig()
	off.DeadAnywayAttacks = false
	ctx := context.Background()
	for _, id := range []string{"judged-127a9d40-2445-s0", "judged-74ce2d84-1903-s1"} {
		p, ok := byID[id]
		if !ok {
			t.Fatalf("no position %s in %s", id, strengthDir)
		}
		for _, r := range Run(ctx, []Position{p}, cur, RunOptions{}).Results {
			if r.Outcome != OutcomeAgree {
				t.Errorf("%s: today's heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
			}
		}
		for _, r := range Run(ctx, []Position{p}, heuristic.NewWithConfig(off), RunOptions{}).Results {
			if r.Outcome == OutcomeAgree {
				t.Errorf("%s: with the switch off it still agrees (%q); it is not what fixes it", r.ID, r.Label)
			}
		}
	}
}
