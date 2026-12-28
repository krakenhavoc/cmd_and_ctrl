package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestGrantedMiraclePositions pins #7970 (Config.MiracleWindowCloses,
// miracle_window.go) on judged64's granted miracle windows: each is the
// judge's move with the switch and a pass without it.
// judged-d9a33676-792-s1 (Cramped Vents) is a known miss for another
// cause: a Room door's unlock trigger is unpriced on its cast.
func TestGrantedMiraclePositions(t *testing.T) {
	want := map[string]bool{
		"judged-1d141191-769-s3": true, // Fate Unraveler for {B}: the wait-for-the-main-phase gate
		"judged-045734f6-864-s1": true, // Soaring Lightbringer for {W}: a hold's pass
	}
	var pos []Position
	for _, p := range loadStrength(t) {
		if want[p.ID] {
			pos = append(pos, p)
		}
	}
	if len(pos) != len(want) {
		t.Fatalf("found %d of the %d positions in %s", len(pos), len(want), strengthDir)
	}
	ctx := context.Background()
	off := heuristic.DefaultConfig()
	off.MiracleWindowCloses = false
	on := Run(ctx, pos, heuristic.New(), RunOptions{})
	without := Run(ctx, pos, heuristic.NewWithConfig(off), RunOptions{})
	for i, r := range on.Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("%s: %s, chose %q (%s), want the miracle cast", r.ID, r.Outcome, r.Label, r.Reason)
		}
		if w := without.Results[i]; w.Label != "Pass priority" {
			t.Errorf("%s with MiracleWindowCloses off: chose %q (%s), want the old pass: the test shows nothing", w.ID, w.Label, w.Reason)
		}
	}
}
