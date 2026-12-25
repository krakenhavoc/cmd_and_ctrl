package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestBot122FlickerLossPosition pins bot122's window for #8223: Cloudshift
// on the bot's own Soulherder with two +1/+1 counters, on an opponent's
// turn with nothing on the stack (seed 12212107 turn 9). It passes with
// Config.OwnFlickerChargesLoss, and is missed with it off.
func TestBot122FlickerLossPosition(t *testing.T) {
	const id = "judged-49fb010c-1772-s3"
	var pos []Position
	for _, p := range loadStrength(t) {
		if p.ID == id {
			pos = append(pos, p)
		}
	}
	if len(pos) != 1 {
		t.Fatalf("%s not in %s", id, strengthDir)
	}
	ctx := context.Background()
	for _, r := range Run(ctx, pos, heuristic.New(), RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
		}
	}
	cfg := heuristic.DefaultConfig()
	cfg.OwnFlickerChargesLoss = false
	for _, r := range Run(ctx, pos, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: passes with the switch off; the switch is not what fixes it", r.ID)
		}
	}
}
