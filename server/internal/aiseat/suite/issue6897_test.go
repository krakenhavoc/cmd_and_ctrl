package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// sagePosition is #6897's Evolution Sage at Lord Windgrace. The owner's
// decision on #7544 changed the answer: Windgrace's controller has a 3/3
// token to block with, and trades it for the Sage.
const sagePosition = "judged-b21546e3-2424-s2"

// issue6897Positions are #6897's windows this change answers: Lord
// Windgrace near its −11 (Atraxa, seed 24403 round 6; Evolution Sage,
// seed 24401 round 10) and Tireless Provisioner paying {2}{2} with an
// untaxed seat open (seed 24401 round 8).
var issue6897Positions = map[string]bool{
	"judged-618ddef7-1033-s0": true,
	"judged-b21546e3-1604-s1": true,
}

// TestAttackTargetsWeighUltimatesAndTaxes pins #6897
// (Config.AttackUltimates, Config.UntaxedFocus): each position is
// answered as judged with the switches and missed without them.
func TestAttackTargetsWeighUltimatesAndTaxes(t *testing.T) {
	all := loadStrength(t)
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

// The Sage still attacks Windgrace when the race leaves out the defender's
// trade (Config.RaceDefenderTradesSpares), and only #6897's switches send
// it there.
func TestSageAttacksWindgraceWithoutTheSpareTrade(t *testing.T) {
	var sage []Position
	for _, p := range loadStrength(t) {
		if p.ID == sagePosition {
			sage = append(sage, p)
		}
	}
	if len(sage) != 1 {
		t.Fatalf("found %d of %s", len(sage), sagePosition)
	}
	agrees := func(cfg heuristic.Config) bool {
		return Run(context.Background(), sage, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0].Outcome == OutcomeAgree
	}
	cfg := heuristic.DefaultConfig()
	if agrees(cfg) {
		t.Errorf("today's heuristic attacks Windgrace; put %s back in issue6897Positions", sagePosition)
	}
	cfg.RaceDefenderTradesSpares = false
	if !agrees(cfg) {
		t.Error("RaceDefenderTradesSpares off: the Sage should attack Windgrace")
	}
	cfg.AttackUltimates, cfg.UntaxedFocus = false, false
	if agrees(cfg) {
		t.Error("with #6897's switches off it still agrees; they are not what sends it")
	}
}
