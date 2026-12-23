package heuristic

import "testing"

// landfall_best_cast_internal_test.go is #7379 (judged36's
// judged-ee4b6db0-520-s0, recaptured from seed 951908 as
// judged-2f651eeb-520-s0): dsc-jump-scare's round 4, four mana up,
// Island in hand and Zimone, Mystery Unraveler in the command zone. The
// frozen view carries Zimone's landfall row as #7379 declares it.
func TestLandfallCommanderGoesBeforeTheLandItIsCastWith(t *testing.T) {
	in := loadStrengthPosition(t, "judged-2f651eeb-520-s0")
	const zimone = "Cast Zimone, Mystery Unraveler from the command zone"
	if got := decidedLabel(t, DefaultConfig(), in); got != zimone {
		t.Errorf("on: chose %q, want Zimone before the Island", got)
	}
	off := DefaultConfig()
	off.LandfallPayoffBestCast = false
	if got := decidedLabel(t, off, in); got != "Play Island" {
		t.Errorf("off: chose %q, want the old Island first; the test no longer shows the switch", got)
	}
}

// TestUndeclaredLandfallCommanderKeepsTheLandFirst is the control: with
// the row undeclared, as the view was before #7379, nothing is a
// landfall payoff and the Island goes first.
func TestUndeclaredLandfallCommanderKeepsTheLandFirst(t *testing.T) {
	in := loadStrengthPosition(t, "judged-2f651eeb-520-s0")
	for si := range in.View.Seats {
		cmd := in.View.Seats[si].Command.Cards
		for i := range cmd {
			for r := range cmd[i].AbilityRows {
				cmd[i].AbilityRows[r].Purpose = nil
			}
		}
	}
	if got := decidedLabel(t, DefaultConfig(), in); got != "Play Island" {
		t.Errorf("chose %q, want the Island first with no declared landfall row", got)
	}
}
