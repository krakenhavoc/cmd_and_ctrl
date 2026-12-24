package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestLookBeforeDrawPosition pins #7647 (Config.LookBeforeDraw): The Grim
// Captain's Locker surveils in the bot's upkeep, before its draw.
func TestLookBeforeDrawPosition(t *testing.T) {
	positions := loadIDs(t, "judged-9c22ffb1-603-s3")
	ctx := context.Background()
	for _, r := range Run(ctx, positions, heuristic.New(), RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("%s: chose %q (%s)", r.ID, r.Label, r.Reason)
		}
	}
	cfg := heuristic.DefaultConfig()
	cfg.LookBeforeDraw = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with LookBeforeDraw off it still agrees; the switch is not what fixes it", r.ID)
		}
	}
}

// TestIdleTapRowsTakenInTheNextWindow is #7647's two positions that stay
// known misses: neither is the last window before the bot's untap. Mikaeus's
// is the postcombat main phase, with the end step to come, and Currency
// Converter's has a trigger on the stack, after which the bot gets priority
// again in the same end step (CR 117.3b). Passing there costs nothing,
// because the bot makes the labelled move in that next window.
func TestIdleTapRowsTakenInTheNextWindow(t *testing.T) {
	for _, pos := range loadIDs(t, "judged-a7c0d61c-531-s3", "judged-c8901cf4-2002-s2") {
		v := &pos.Input.View
		v.Turn.Step, v.Turn.Phase = "end", "ending"
		v.Turn.Upcoming = v.Turn.Upcoming[len(v.Turn.Upcoming)-1:]
		v.StackItems = nil
		for _, r := range Run(context.Background(), []Position{pos}, heuristic.New(), RunOptions{}).Results {
			if r.Outcome != OutcomeAgree {
				t.Errorf("%s in the end step, stack empty: chose %q (%s)", r.ID, r.Label, r.Reason)
			}
		}
	}
}
