package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// removal_over_line_test.go is judged146's #10212 (removal_over_line.go):
// held instant removal that no hold keeps open is cast now when it is
// worth clearly more than the line that would spend its mana.

// sizedGraspTable is graspTable with Torbran a tp/tp and the four-drop a
// pw/pw: the bigger Torbran, the more the Grasp is worth.
func sizedGraspTable(t *testing.T, tp, pw int) aiseat.Input {
	t.Helper()
	in := graspTable(t, "Big", "{3}{B}")
	for i := range in.View.Seats[0].Hand.Cards {
		if c := &in.View.Seats[0].Hand.Cards[i]; c.Name == "Big" {
			c.Power, c.Toughness = pw, pw
		}
	}
	for i := range in.View.Battlefield.Cards {
		if c := &in.View.Battlefield.Cards[i]; c.Name == "Torbran" {
			c.Power, c.Toughness = tp, tp
		}
	}
	return in
}

// Seed 14610105's shape: the four-drop (+11.85) is worth more than half
// the Grasp at a 10/10 Torbran (+22.35), so holdUp lets it spend the
// Grasp's mana, but the Grasp now is worth far more than the four-drop.
// It is cast.
func TestHeldRemovalCastOverTheLineThatStrandsIt(t *testing.T) {
	in := sizedGraspTable(t, 10, 10)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Grasp Torbran" {
		t.Errorf("chose %q, want Infernal Grasp at Torbran now, not the four-drop that strands it", got)
	}
	if got := chose(t, in, decide(t, noRemovalMana(), in)); got != "Cast Big" {
		t.Errorf("with HoldRemovalMana off chose %q; the test no longer shows the difference", got)
	}
}

// The rule leaves the other answers alone: a four-drop worth less than
// half the Grasp loses to the hold, one within removalNowMargin of the
// Grasp is cast (judged-ac717378-377-s2's shape: Swords +6.63 over a
// +6.31 development), and so is one worth more than the Grasp.
func TestHeldRemovalOverLineKeepsTheOtherAnswers(t *testing.T) {
	for _, c := range []struct {
		tp, pw int
		want   string
	}{
		{10, 8, "Pass priority"},
		{2, 4, "Cast Big"},
		{10, 16, "Cast Big"},
	} {
		in := sizedGraspTable(t, c.tp, c.pw)
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != c.want {
			t.Errorf("Torbran %d/%d, a %d/%d for four: chose %q, want %q", c.tp, c.tp, c.pw, c.pw, got, c.want)
		}
	}
}

// A line that leaves the Grasp's mana keeps it held for an opponent's
// turn (TestHeldRemovalLetsDevelopmentThatFits is the same window).
func TestHeldRemovalOverLineLeavesAFittingLine(t *testing.T) {
	in := graspTable(t, "Bear", "{1}{B}")
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Bear" {
		t.Errorf("chose %q, want the two-drop that leaves Infernal Grasp's mana", got)
	}
}
