package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestTakeKeepsCrackMana8312 is judged81's Clues (seed 8181207, round
// 11, precombat main): an empty hand, three Clues and four open mana
// (judged-fbb15987-2479-s0). Today's heuristic keeps the mana for a
// Clue; with TakeKeepsCrackMana off it activates Tocasia's Dig Site's
// surveil 1, as it did on develop, and no Clue is cracked that turn.
func TestTakeKeepsCrackMana8312(t *testing.T) {
	byID := map[string]Position{}
	for _, p := range loadStrength(t) {
		byID[p.ID] = p
	}
	const id = "judged-fbb15987-2479-s0"
	pos, ok := byID[id]
	if !ok {
		t.Fatalf("%s is not in %s", id, strengthDir)
	}
	ctx := context.Background()
	for _, r := range Run(ctx, []Position{pos}, heuristic.New(), RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q (%s)", id, r.Label, r.Reason)
		}
	}
	off := heuristic.DefaultConfig()
	off.TakeKeepsCrackMana = false
	for _, r := range Run(ctx, []Position{pos}, heuristic.NewWithConfig(off), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with TakeKeepsCrackMana off it still chose %q (%s)", id, r.Label, r.Reason)
		}
	}
}
