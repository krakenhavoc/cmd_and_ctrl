package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestRemovalIsNotSpentOnAPoke pins #6700's
// Config.HoldRemovalThroughPokes. judged-199558c5-208-s2: on turn 2 at 40
// life the bot holds Infernal Grasp and Generous Gift, and a 1/1 Goldvein
// Hydra attacks it. judged-c8e108c7-284-s1 (#6719): Swords to Plowshares and
// Cyclonic Rift in hand at 39 life, and a 2/1 Skymarcher Aspirant attacks.
// Today's heuristic passes both; with the switch off it spends the Grasp
// and the Rift.
func TestRemovalIsNotSpentOnAPoke(t *testing.T) {
	positions := loadIDs(t, "judged-199558c5-208-s2", "judged-c8e108c7-284-s1")
	cur, err := tiers.New(tiers.Heuristic, tiers.Options{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, r := range Run(ctx, positions, cur, RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q", r.ID, r.Label)
		}
	}
	cfg := heuristic.DefaultConfig()
	cfg.HoldRemovalThroughPokes = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with HoldRemovalThroughPokes off it still agrees; the switch is not what fixes it", r.ID)
		}
	}
}
