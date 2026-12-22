package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestFreeActivationsWaitPositions pins #7217 (Config.ActivationsWaitOffTurn):
// in the bot's own precombat main, Woe Strider keeps its untapped Goat
// (seed 195810, turn 18), Temple Bell waits with every land tapped and the
// land drop used (seed 196503, turn 26), and Bloodstained Mire is not
// cracked for a land whose mana unlocks nothing, so Birds of Paradise is
// cast instead (seed 197009, turn 15). Without the switch each is taken.
func TestFreeActivationsWaitPositions(t *testing.T) {
	ids := map[string]bool{
		"judged-96a8ac2f-762-s3":  true,
		"judged-5822daf4-1420-s1": true,
		"judged-af6bbc96-565-s1":  true,
	}
	all, err := Load(strengthDir)
	if err != nil {
		t.Fatal(err)
	}
	var positions []Position
	for _, p := range all {
		if ids[p.ID] {
			positions = append(positions, p)
		}
	}
	if len(positions) != len(ids) {
		t.Fatalf("found %d of the %d positions in %s", len(positions), len(ids), strengthDir)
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
	cfg := heuristic.DefaultConfig()
	cfg.ActivationsWaitOffTurn = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with ActivationsWaitOffTurn off it still agrees; the switch is not what fixes it", r.ID)
		}
	}
}
