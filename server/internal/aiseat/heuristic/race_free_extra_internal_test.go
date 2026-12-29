package heuristic

import (
	"context"
	"strings"
	"testing"
)

// TestRaceSendsAFreeAttackerThatCantBlock is #3615 judged40's
// judged-3062907e-1217-s3: an attrition plan has declared Gisa and
// Glamer Spinners, and Phoenix of Ash, flying and unable to block, has no
// flier across the table to stop it. It is no part of the reserve, so it
// attacks. Off, the plan keeps it home, as before. Config.
// RaceDefenderTradesSpares (#7544) finds the attack too, by another plan,
// so it is off in the switch's own comparison. So is
// Config.RaceSurvivesSecondCrack (#10112): it refuses the plan that keeps
// Phoenix home, and the attack comes from the plain attack price instead.
func TestRaceSendsAFreeAttackerThatCantBlock(t *testing.T) {
	in := loadStrengthInput(t, "judged-3062907e-1217-s3")
	pick := func(cfg Config) string {
		d, err := NewWithConfig(cfg).Decide(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		return in.Moves[d.Index].Label
	}
	if got := pick(DefaultConfig()); got != "Attack heuristic0 with Phoenix of Ash" &&
		got != "Attack heuristic1 with Phoenix of Ash" && got != "Attack heuristic2 with Phoenix of Ash" {
		t.Errorf("chose %q, want Phoenix of Ash to attack", got)
	}
	alone := DefaultConfig()
	alone.RaceDefenderTradesSpares = false
	alone.RaceSurvivesSecondCrack = false
	if got := pick(alone); !strings.Contains(got, "with Phoenix of Ash") {
		t.Errorf("RaceDefenderTradesSpares off: chose %q, want Phoenix of Ash to attack", got)
	}
	off := alone
	off.RaceSendsFreeExtras = false
	if got := pick(off); got != "Pass priority" {
		t.Errorf("switch off: chose %q, want the plan's pass, as before", got)
	}
}

// TestRaceStillKeepsABlockableExtraHome is judged40's
// judged-ed97f330-1181-s2 as a guard on the switch's reach: Rendmaw and
// Bolg can be blocked and can block, so the race still keeps them home
// (#7413's second window is not this switch's). Config.RaceSpendsSpareReserve
// is off here: it is the switch that sends Rendmaw in this window
// (race_spare_reserve.go, suite TestRaceSpendsTheSpareReserveAtASeatOnThree).
func TestRaceStillKeepsABlockableExtraHome(t *testing.T) {
	in := loadStrengthInput(t, "judged-ed97f330-1181-s2")
	cfg := DefaultConfig()
	cfg.RaceSpendsSpareReserve = false
	d, err := NewWithConfig(cfg).Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if got := in.Moves[d.Index].Label; got != "Pass priority" {
		t.Errorf("chose %q, want the race's pass", got)
	}
}
