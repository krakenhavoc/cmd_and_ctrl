package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestDeadlyTempestOnTheBoardAboutToKill8130 is judged74's Deadly Tempest
// window (judged-8e410fd4-1052-s1, seed 7474205): at 16 life, the table's
// lowest, the wipe takes five opposing creatures with 14 power. Today's
// heuristic casts it; with WipeReserveUnderPressure off the whole wipe
// reserve prices it at −0.37 and the bot casts Necromancy, as in the game.
func TestDeadlyTempestOnTheBoardAboutToKill8130(t *testing.T) {
	const id = "judged-8e410fd4-1052-s1"
	var pos Position
	for _, p := range loadStrength(t) {
		if p.ID == id {
			pos = p
		}
	}
	if pos.ID != id {
		t.Fatalf("%s is not in %s", id, strengthDir)
	}
	ctx := context.Background()
	for _, r := range Run(ctx, []Position{pos}, heuristic.New(), RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("today's heuristic chose %q (%s)", r.Label, r.Reason)
		}
	}
	cfg := heuristic.DefaultConfig()
	cfg.WipeReserveUnderPressure = false
	for _, r := range Run(ctx, []Position{pos}, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Error("with WipeReserveUnderPressure off it still agrees; the switch is not what fixes it")
		}
	}
}
