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

// TestOwnCombatSweepThatTakesTheAttackersWaits is #10401 (data196, 2HG seed
// 61961703, s838): Evacuation cast in the bot's own declare-attackers
// step, after its attack, bounced its own attackers with the blockers.
// The window above with Grumgully untapped, and the Rift's overload made
// to return every nonland permanent (its own Karn, the attacker,
// included): it clears no blocker for an attacker it leaves in combat, so
// it stays held. With the overload as printed it still goes.
func TestOwnCombatSweepThatTakesTheAttackersWaits(t *testing.T) {
	held := func(symmetric bool) bool {
		t.Helper()
		in := loadWindow(t, "10320-rift-own-combat")
		for i := range in.View.Battlefield.Cards {
			if c := &in.View.Battlefield.Cards[i]; c.Name == "Grumgully, the Generous" {
				c.Tapped = false
			}
		}
		rift := -1
		for i := range in.Moves {
			if in.Moves[i].Label == riftOverload {
				rift = i
			}
		}
		if rift < 0 {
			t.Fatal("no Rift overload in the window")
		}
		p := NewWithConfig(DefaultConfig())
		st := p.newState(in)
		if symmetric {
			card := st.castCard(decode[castParams](in.Moves[rift].Params))
			if card == nil || len(card.AlternativeCosts) == 0 || card.AlternativeCosts[0].Purpose == nil || card.AlternativeCosts[0].Purpose.Sweep == nil {
				t.Fatal("the Rift's overload declares no sweep")
			}
			card.AlternativeCosts[0].Purpose.Sweep.OpponentsOnly = false
		}
		return p.holdsInstantSweep(st, in.Moves[rift], func(string) bool { return false })
	}
	if held(false) {
		t.Error("the printed overload is held, want it released for the untapped Grumgully (#10320)")
	}
	if !held(true) {
		t.Error("a sweep that also returns the bot's attacker was released, want it held: it clears no blocker for an attack it ends")
	}
}
