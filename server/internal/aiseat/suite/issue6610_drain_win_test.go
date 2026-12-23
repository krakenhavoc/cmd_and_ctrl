package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestElendaDrainWin pins #6610's two Elenda windows (Config.DrainWinsNow,
// drain_win.go): Spawning Pit, Teysa Karlov and a death drain, with
// Elenda's Vampires to feed it, on the last opponent's turn
// (judged-1fead797-1582-s2) and with the bot's own triggers on the stack
// (judged-60d3ebac-2032-s3). The frozen views carry the declarations of
// Elenda's two rows, and that Elas's and Pitiless Plunderer's rows see
// only another creature's death, re-applied additively as a live view has
// them. Answered as judged with the switch, missed without it.
func TestElendaDrainWin(t *testing.T) {
	positions := loadIDs(t, "judged-1fead797-1582-s2", "judged-60d3ebac-2032-s3")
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
	cfg := heuristic.DefaultConfig()
	cfg.DrainWinsNow = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with DrainWinsNow off it still agrees; the switch is not what fixes it", r.ID)
		}
	}
}
