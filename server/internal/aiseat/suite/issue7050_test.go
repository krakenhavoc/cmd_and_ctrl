package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestRockPaysForTheCommanderPosition pins #7050 (Config.LandSpendRocks):
// Bello's deck on turn 3 (blc precon table, seed 91416) plays the Forest,
// whose mana casts Gruul Signet and then Bello off the Signet, over
// Temple of Abandon. Without the switch the land drop's spend search
// reads the Forest as idle and plays the tapland.
func TestRockPaysForTheCommanderPosition(t *testing.T) {
	const id = "judged-2e4c6255-374-s1"
	all, err := Load(strengthDir)
	if err != nil {
		t.Fatal(err)
	}
	var positions []Position
	for _, p := range all {
		if p.ID == id {
			positions = append(positions, p)
		}
	}
	if len(positions) != 1 {
		t.Fatalf("position %s not found in %s", id, strengthDir)
	}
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
	cfg.LandSpendRocks = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with LandSpendRocks off it still agrees; the switch is not what fixes it", r.ID)
		}
	}
}
