package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestSacrificeKillsAtInstantSpeed pins two of #6610's aristocrats windows
// (Config.SacrificeKills): Spawning Pit with Elas il-Kor and Teysa Karlov,
// the bot's own triggers still on the stack, and the Pit with Blood
// Artist, Teysa and Elenda on the last opponent's turn. The second
// window's frozen view carries Elenda's two row declarations (#6917,
// #7141), re-applied additively as a live view has them. Answered as
// judged with the switch, missed without it.
func TestSacrificeKillsAtInstantSpeed(t *testing.T) {
	positions := loadIDs(t, "judged-60d3ebac-2032-s3", "judged-1fead797-1582-s2")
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
	cfg.SacrificeKills = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with SacrificeKills off it still agrees; the switch is not what fixes it", r.ID)
		}
	}
}
