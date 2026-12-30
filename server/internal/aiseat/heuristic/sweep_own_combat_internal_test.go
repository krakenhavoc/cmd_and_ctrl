package heuristic

import "testing"

// riftOverload is the window's overloaded Cyclonic Rift.
const riftOverload = "Cast Cyclonic Rift (Overload {6}{U})"

// TestOwnCombatSweepWaitsWithNoBlockerToClear is #10320's window (look44,
// seed 44440302, round 11): mono-blue artifacts has declared Karn at
// heuristic1, whose only creatures are tapped, and holds the Rift's
// overload with Counterspell, Negate and Swan Song. Under the switch the
// Rift waits; off, it goes in the declare-attackers step as before.
func TestOwnCombatSweepWaitsWithNoBlockerToClear(t *testing.T) {
	in := loadWindow(t, "10320-rift-own-combat")
	if got := decideLabel(t, DefaultConfig(), in); got == riftOverload {
		t.Errorf("chose %q with no blocker to clear, want the Rift held", got)
	}
	off := DefaultConfig()
	off.SweepOwnCombatNeedsBlocker = false
	if got := decideLabel(t, off, in); got != riftOverload {
		t.Errorf("switch off: chose %q, want %q as before", got, riftOverload)
	}
}

// TestOwnCombatSweepClearsAnUntappedBlocker: with heuristic1's Grumgully
// untapped, the Rift takes a creature that could block Karn before blocks,
// and goes.
func TestOwnCombatSweepClearsAnUntappedBlocker(t *testing.T) {
	in := loadWindow(t, "10320-rift-own-combat")
	found := false
	for i := range in.View.Battlefield.Cards {
		if c := &in.View.Battlefield.Cards[i]; c.Name == "Grumgully, the Generous" {
			c.Tapped = false
			found = true
		}
	}
	if !found {
		t.Fatal("no Grumgully in the window")
	}
	if got := decideLabel(t, DefaultConfig(), in); got != riftOverload {
		t.Errorf("chose %q, want %q for the blocker it clears", got, riftOverload)
	}
}
