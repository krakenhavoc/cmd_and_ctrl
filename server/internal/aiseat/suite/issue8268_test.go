package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestTakeKeepsFlashMana8268 is judged79's seed 7979207, seat 2, rounds 11
// and 13: with ten lands open and Ancient Stone Idol ({10}, flash) held
// for the end step before its turn, the bot activated Cemetery Reaper at
// begin combat and left the Idol uncastable. Today's heuristic keeps the
// mana (judged-4c1ca250-2147-s2, judged-4c1ca250-2505-s2); with
// TakeKeepsFlashMana off it activates the Reaper, as in the game.
func TestTakeKeepsFlashMana8268(t *testing.T) {
	want := map[string]bool{"judged-4c1ca250-2147-s2": true, "judged-4c1ca250-2505-s2": true}
	var pos []Position
	for _, p := range loadStrength(t) {
		if want[p.ID] {
			pos = append(pos, p)
		}
	}
	if len(pos) != len(want) {
		t.Fatalf("found %d of the %d #8268 positions in %s", len(pos), len(want), strengthDir)
	}
	ctx := context.Background()
	for _, r := range Run(ctx, pos, heuristic.New(), RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q (%s), want the mana kept for the Idol", r.ID, r.Label, r.Reason)
		}
	}
	off := heuristic.DefaultConfig()
	off.TakeKeepsFlashMana = false
	for _, r := range Run(ctx, pos, heuristic.NewWithConfig(off), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with TakeKeepsFlashMana off it chose %q (%s), want the game's Reaper activation", r.ID, r.Label, r.Reason)
		}
	}
}
