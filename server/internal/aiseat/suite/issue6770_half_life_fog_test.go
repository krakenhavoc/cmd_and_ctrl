package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestMasteryLeavesTakeTheBaitsMana pins #6770's judged42 window
// (Config.FogSavesHalfLife): at 38 life against a board that deals 20, four
// lands stay open for Take the Bait. Without the switch Mastery of the
// Unseen manifests with them.
func TestMasteryLeavesTakeTheBaitsMana(t *testing.T) {
	var positions []Position
	for _, p := range loadStrength(t) {
		if p.ID == "judged-982a753d-1523-s0" {
			positions = append(positions, p)
		}
	}
	if len(positions) != 1 {
		t.Fatalf("found %d positions in %s", len(positions), strengthDir)
	}
	off := heuristic.DefaultConfig()
	off.FogSavesHalfLife = false
	// #8066: with RockFundsPastUnpayableInstants, Laser Screwdriver goes
	// before Mastery's {3}{W} (Take the Bait's four can't follow the
	// activation alone), which is this position's answer too. Off here,
	// so the test still shows what FogSavesHalfLife does on its own.
	off.RockFundsPastUnpayableInstants = false
	ctx := context.Background()
	if r := Run(ctx, positions, heuristic.New(), RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
		t.Errorf("today's heuristic chose %q", r.Label)
	}
	if r := Run(ctx, positions, heuristic.NewWithConfig(off), RunOptions{}).Results[0]; r.Outcome == OutcomeAgree {
		t.Error("with the switch off it still agrees; it is not what fixes it")
	}
}
