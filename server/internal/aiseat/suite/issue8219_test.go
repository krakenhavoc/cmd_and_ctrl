package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestBot122GraveyardExilePositions pins bot122's windows for #8219:
// Tormod's Crypt sacrificed on turn 1 into four empty graveyards (seed
// 12212102), and Relic of Progenitus's exile-all on turn 3 with only the
// bot's own Three Visits to exile (12212300). Each passes with
// Config.HoldGraveyardExileRows, and is missed with it off.
func TestBot122GraveyardExilePositions(t *testing.T) {
	ids := map[string]bool{"judged-0a2dac31-19-s2": true, "judged-77ae6bad-322-s0": true}
	var pos []Position
	for _, p := range loadStrength(t) {
		if ids[p.ID] {
			pos = append(pos, p)
		}
	}
	if len(pos) != len(ids) {
		t.Fatalf("found %d of the %d bot122 positions in %s", len(pos), len(ids), strengthDir)
	}
	ctx := context.Background()
	for _, r := range Run(ctx, pos, heuristic.New(), RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
		}
	}
	cfg := heuristic.DefaultConfig()
	cfg.HoldGraveyardExileRows = false
	for _, r := range Run(ctx, pos, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: passes with the switch off; the switch is not what fixes it", r.ID)
		}
	}
}
