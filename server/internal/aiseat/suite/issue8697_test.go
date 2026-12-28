package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestGoadBuffer8697Position pins #8697's position, missed with its switch
// off: with heuristic1's army goaded at a bot on 39, heuristic3 on 8 is the
// seat it has to attack, so the spare attacker goes at heuristic1
// (Config.GoadBufferSeat).
func TestGoadBuffer8697Position(t *testing.T) {
	const id = "judged-ac9f6b48-1319-s0"
	var positions []Position
	for _, p := range loadStrength(t) {
		if p.ID == id {
			positions = append(positions, p)
		}
	}
	if len(positions) != 1 {
		t.Fatalf("no %s in %s", id, strengthDir)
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
	off := heuristic.DefaultConfig()
	off.GoadBufferSeat = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(off), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: passes with GoadBufferSeat off; the switch is not what fixes it", r.ID)
		}
	}
}
