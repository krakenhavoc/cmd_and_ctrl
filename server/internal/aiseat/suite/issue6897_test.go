package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// issue6897Positions are #6897's windows this change answers: Lord
// Windgrace near its −11 (Atraxa, seed 24403 round 6; Evolution Sage,
// seed 24401 round 10) and Tireless Provisioner paying {2}{2} with an
// untaxed seat open (seed 24401 round 8).
var issue6897Positions = map[string]bool{
	"judged-618ddef7-1033-s0": true,
	"judged-b21546e3-2424-s2": true,
	"judged-b21546e3-1604-s1": true,
}

// TestAttackTargetsWeighUltimatesAndTaxes pins #6897
// (Config.AttackUltimates, Config.UntaxedFocus): each position is
// answered as judged with the switches and missed without them.
func TestAttackTargetsWeighUltimatesAndTaxes(t *testing.T) {
	all, err := Load(strengthDir)
	if err != nil {
		t.Fatal(err)
	}
	var positions []Position
	for _, p := range all {
		if issue6897Positions[p.ID] {
			positions = append(positions, p)
		}
	}
	if len(positions) != len(issue6897Positions) {
		t.Fatalf("found %d of the %d #6897 positions in %s", len(positions), len(issue6897Positions), strengthDir)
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
	cfg.AttackUltimates = false
	cfg.UntaxedFocus = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with the switches off it still agrees; they are not what fixes it", r.ID)
		}
	}
}
