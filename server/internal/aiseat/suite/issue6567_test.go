package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/pinned"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestAnEdictGivesUpATokenNotSai pins #6567: facing Dictate of Erebos
// with three Thopter tokens, the heuristic sacrificed Sai, Master
// Thopterist, its commander. sacrificeLoss (#6577) now adds the
// commander's worth and the recast tax, so both windows the issue named
// give up something else. The pinned heuristic, from before that change,
// still gives up Sai: the positions measure the fix, not a quirk of the
// board.
func TestAnEdictGivesUpATokenNotSai(t *testing.T) {
	all, err := Load(strengthDir)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{
		"sacrifice-token-579c770a-2197-s2": true,
		"sacrifice-token-579c770a-2280-s2": true,
	}
	var positions []Position
	for _, p := range all {
		if want[p.ID] {
			positions = append(positions, p)
		}
	}
	if len(positions) != len(want) {
		t.Fatalf("found %d of the %d #6567 positions in %s", len(positions), len(want), strengthDir)
	}
	cur, err := tiers.New(tiers.Heuristic, tiers.Options{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, r := range Run(ctx, positions, cur, RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q; an edict with Thopter tokens on the board must keep the commander", r.ID, r.Label)
		}
	}
	for _, r := range Run(ctx, positions, pinned.New().Policy, RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: the pinned heuristic (%s) now keeps Sai too; the position no longer tells the fix apart", r.ID, pinned.Commit)
		}
	}
}
