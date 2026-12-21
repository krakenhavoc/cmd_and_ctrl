package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestBlockerIsNotSacrificedIntoCordialVampire pins #6700's
// Config.EarlyDeathGrowth on judged-babdf269-1398-s1: Meren of Clan Nel
// Toth is blocking and dies in combat anyway, but sacrificing it to
// Umbral Collar Zealot in the declare blockers step fires the attacking
// seat's Cordial Vampire before damage, a counter on each unblocked
// Vampire at the bot, for one surveil. Today's heuristic passes; with
// the switch off it sacrifices.
func TestBlockerIsNotSacrificedIntoCordialVampire(t *testing.T) {
	const id = "judged-babdf269-1398-s1"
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
		t.Fatalf("found %d positions named %s in %s", len(positions), id, strengthDir)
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
	cfg.EarlyDeathGrowth = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with EarlyDeathGrowth off it still agrees; the switch is not what fixes it", r.ID)
		}
	}
}
