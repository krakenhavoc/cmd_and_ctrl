package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestSwordsLeavesTheSmallAttackerForGhalta pins #6767's in-combat slice
// (Config.BestPickInCombat): judged16's window 1bb0c424-883 (table T5,
// seed 81511), re-played on develop ca9f29188. In an opponent's
// declare-attackers step, at 16 life, a 2/4 Six and a 3/3 Elephant attack
// the bot while a 12/12 Ghalta stays home. The hold keeps Swords to
// Plowshares' Ghalta pick (+18.19) for later and released the attacker
// pick (+4.52), so the card went at Six. Without the switch it still does.
func TestSwordsLeavesTheSmallAttackerForGhalta(t *testing.T) {
	all, err := Load(strengthDir)
	if err != nil {
		t.Fatal(err)
	}
	var positions []Position
	for _, p := range all {
		if p.ID == "held-pick-7902cea1-883-s0" {
			positions = append(positions, p)
		}
	}
	if len(positions) != 1 {
		t.Fatalf("found %d #6767 positions in %s", len(positions), strengthDir)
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
	cfg.BestPickInCombat = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with the switch off it still agrees; it is not what fixes it", r.ID)
		}
	}
}
