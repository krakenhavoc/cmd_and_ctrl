package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/pinned"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// issue6722Positions are #6722's wipes held in lost games: Olivia's Wrath
// against Avenger of Zendikar's Plants (D 5007 sw) and against a board
// the bot's Vampires then swing through (D 5014 sw), and Blasphemous Act
// displaced by Kynaios and Tiro, which it would have killed, and E 5022
// un's top-ranked Austere Command, which the two-turn rock comparison put
// off for the same Kynaios.
var issue6722Positions = map[string]bool{
	"judged-42119cdf-2417-s2":     true,
	"judged-f3a8da02-2746-s1":     true,
	"judged-f855b256-1803-s3":     true,
	"plan-sweep-f1022c92-2018-s0": true,
}

// TestTheWipeThatSavesItIsCast pins #6722. The two Olivia's Wrath windows
// pass by #6703's count of the Vampires, once their frozen views carry
// the sweep the wire now declares. The Blasphemous Act window passes by
// Config.PlanSweepsPaidFirst: Kynaios's end-step land read as ramp, so
// the turn plan kept the commander before the sweep that kills it. The
// pinned heuristic misses both Wrath windows; it casts the Act, from
// before the turn plan reordered a sweep at all, so that window is
// checked against the switch instead. The Austere Command window passes
// by #6710's PlanKeepsSweeps (a line holding a sweep is not deferred),
// merged after the games were played.
func TestTheWipeThatSavesItIsCast(t *testing.T) {
	all := loadStrength(t)
	var positions []Position
	for _, p := range all {
		if issue6722Positions[p.ID] {
			positions = append(positions, p)
		}
	}
	if len(positions) != len(issue6722Positions) {
		t.Fatalf("found %d of the %d #6722 positions in %s", len(positions), len(issue6722Positions), strengthDir)
	}
	cur, err := tiers.New(tiers.Heuristic, tiers.Options{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, r := range Run(ctx, positions, cur, RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q; the wipe is the move", r.ID, r.Label)
		}
	}
	for _, r := range Run(ctx, positions, pinned.New().Policy, RunOptions{}).Results {
		if r.ID != "judged-f855b256-1803-s3" && r.Outcome == OutcomeAgree {
			t.Errorf("%s: the pinned heuristic (%s) casts the wipe too; the position no longer tells the fix apart", r.ID, pinned.Commit)
		}
	}
	// #8078's HeldSweepChargesBody also casts the Act first: it charges
	// Kynaios for the held Act that would kill him. All three are off here.
	cfg := heuristic.DefaultConfig()
	cfg.PlanSweepsPaidFirst = false
	cfg.HeldSweepChargesBody = false
	// #8116's CountLastOpponentOnce also passes it heads-up; off too.
	cfg.CountLastOpponentOnce = false
	// #8512's SweepCommanderRecast also casts it: Kynaios, swept, costs
	// his recast. Off too.
	cfg.SweepCommanderRecast = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.ID == "judged-f855b256-1803-s3" && r.Outcome == OutcomeAgree {
			t.Errorf("%s: with PlanSweepsPaidFirst off the plan still casts the Act first; the switch is not what fixes it", r.ID)
		}
	}
}
