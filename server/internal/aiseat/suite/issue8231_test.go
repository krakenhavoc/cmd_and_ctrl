package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestBlockSetUnderAShield8231 is judged78's Selfless Squire combat (seed
// 7878203, seat 0, round 11, heads-up at 11 life). The Squire's enters
// trigger has prevented all damage to the bot this turn, and two blockers
// are already on Kodama of the East Tree. Today's heuristic finishes
// blocking (judged-6a38ef1c-1928-s0); with BlockSetReadsShields off,
// #3066's set that survives forces a third blocker onto Kodama at −1.20,
// as in the game.
func TestBlockSetUnderAShield8231(t *testing.T) {
	var pos Position
	for _, p := range loadStrength(t) {
		if p.ID == "judged-6a38ef1c-1928-s0" {
			pos = p
		}
	}
	if pos.ID == "" {
		t.Fatalf("judged-6a38ef1c-1928-s0 is not in %s", strengthDir)
	}
	ctx := context.Background()
	for _, r := range Run(ctx, []Position{pos}, heuristic.New(), RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("today's heuristic chose %q (%s), want Done blocking", r.Label, r.Reason)
		}
	}
	off := heuristic.DefaultConfig()
	off.BlockSetReadsShields = false
	for _, r := range Run(ctx, []Position{pos}, heuristic.NewWithConfig(off), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("with BlockSetReadsShields off it chose %q (%s), want the game's block", r.Label, r.Reason)
		}
	}
}
