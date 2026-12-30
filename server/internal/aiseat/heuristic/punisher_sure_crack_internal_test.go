package heuristic

import (
	"strings"
	"testing"
)

// sureCrackFifth is the window's fifth attacker, the one that sets off
// Aurelia, the Law Above's five-attacker trigger.
const sureCrackFifth = "Attack heuristic1 with Insect"

// TestPunisherKeepsHomeTheFiringIntoASureCrack is #10316's window (look44,
// seed 44440204, round 6): mono-green stompy on 13, four attackers
// declared at heuristic1 (18), and the fifth would fire Aurelia's 3 damage
// at it, leaving 10 beside her 10/8 first-strike flier with protection
// from green. Under the switch the bot stops at four; off, it sends the
// fifth as before.
func TestPunisherKeepsHomeTheFiringIntoASureCrack(t *testing.T) {
	in := loadWindow(t, "10316-aurelia-sure-crack")
	d, err := NewWithConfig(DefaultConfig()).Decide(t.Context(), in)
	if err != nil {
		t.Fatal(err)
	}
	if got := in.Moves[d.Index].Label; got != "Pass priority" || !strings.Contains(d.Reason, "in reach of heuristic2") {
		t.Errorf("chose %q (%s), want the pass that keeps the fifth attacker home", got, d.Reason)
	}
	off := DefaultConfig()
	off.PunisherSureCrack = false
	if got := decideLabel(t, off, in); got != sureCrackFifth {
		t.Errorf("switch off: chose %q, want %q as before", got, sureCrackFifth)
	}
}

// TestPunisherSureCrackSendsTheGameEndingKill: with heuristic2 and
// heuristic3 out of the game, the kill at heuristic1 wins it, and the
// fifth attacker goes.
func TestPunisherSureCrackSendsTheGameEndingKill(t *testing.T) {
	in := loadWindow(t, "10316-aurelia-sure-crack")
	for i := range in.View.Seats {
		if s := &in.View.Seats[i]; s.Name == "heuristic2" || s.Name == "heuristic3" {
			s.Eliminated = true
		}
	}
	if got := decideLabel(t, DefaultConfig(), in); got != sureCrackFifth {
		t.Errorf("chose %q, want the game-ending %q", got, sureCrackFifth)
	}
}

// TestPunisherSureCrackOutOfReach: on 30 the firing leaves the bot on 27,
// out of Aurelia's 10, and the fifth attacker goes.
func TestPunisherSureCrackOutOfReach(t *testing.T) {
	in := loadWindow(t, "10316-aurelia-sure-crack")
	for i := range in.View.Seats {
		if s := &in.View.Seats[i]; s.ID == in.Seat.String() {
			s.Life = 30
		}
	}
	if got := decideLabel(t, DefaultConfig(), in); got != sureCrackFifth {
		t.Errorf("chose %q, want %q out of reach", got, sureCrackFifth)
	}
}
