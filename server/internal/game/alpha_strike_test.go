package game

import "testing"

// alpha_strike_test.go — alpha strike (S82 gap7 f158, #6479), read as the
// first combat damage step's participants are taken.

// An attacker with alpha strike blocked by a creature that comes after it
// alphabetically has first strike: it kills the 2/2 blocker before the
// blocker deals damage.
func TestAlphaStrikeAttackerBlockedByALaterNameStrikesFirst(t *testing.T) {
	g := newActiveGame(t)
	atk, def := g.Seats[0], g.Seats[1]
	bear := pushDamageStepCreature(g, atk, "Aardvark", 2, 2, KeywordAlphaStrike)
	zebra := pushDamageStepCreature(g, def, "Zebra", 2, 2)
	declareAttacks(t, g, bear)
	if err := g.DeclareBlocker(zebra, bear); err != nil {
		t.Fatalf("DeclareBlocker: %v", err)
	}
	if _, err := g.AdvanceStep(); err != nil {
		t.Fatalf("AdvanceStep: %v", err)
	}
	if g.Turn.Step != StepFirstStrikeDamage {
		t.Fatalf("step: got %q, want the first-strike damage step", g.Turn.Step)
	}
	if onBattlefield(g, zebra) || !onBattlefield(g, bear) {
		t.Fatalf("the later-named blocker should have died before dealing damage (zebra %v, aardvark %v)", onBattlefield(g, zebra), onBattlefield(g, bear))
	}
}

// A blocker with alpha strike blocking a creature that comes after it
// alphabetically has first strike too.
func TestAlphaStrikeBlockerBlockingALaterNameStrikesFirst(t *testing.T) {
	g := newActiveGame(t)
	atk, def := g.Seats[0], g.Seats[1]
	zebra := pushDamageStepCreature(g, atk, "Zebra", 2, 2)
	bear := pushDamageStepCreature(g, def, "aardvark", 2, 2, KeywordAlphaStrike)
	declareAttacks(t, g, zebra)
	if err := g.DeclareBlocker(bear, zebra); err != nil {
		t.Fatalf("DeclareBlocker: %v", err)
	}
	if _, err := g.AdvanceStep(); err != nil {
		t.Fatalf("AdvanceStep: %v", err)
	}
	if g.Turn.Step != StepFirstStrikeDamage || onBattlefield(g, zebra) || !onBattlefield(g, bear) {
		t.Fatalf("step %q, zebra alive %v, aardvark alive %v: the alpha striker should kill first", g.Turn.Step, onBattlefield(g, zebra), onBattlefield(g, bear))
	}
}

// The other way round, or an equal name, is no first strike: both die in the
// one damage step.
func TestAlphaStrikeNeedsALaterName(t *testing.T) {
	for _, tc := range []struct{ mine, theirs string }{{"Zebra", "Aardvark"}, {"Bear", "Bear"}} {
		g := newActiveGame(t)
		atk, def := g.Seats[0], g.Seats[1]
		a := pushDamageStepCreature(g, atk, tc.mine, 2, 2, KeywordAlphaStrike)
		b := pushDamageStepCreature(g, def, tc.theirs, 2, 2)
		declareAttacks(t, g, a)
		if err := g.DeclareBlocker(b, a); err != nil {
			t.Fatalf("DeclareBlocker: %v", err)
		}
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
		if g.Turn.Step != StepCombatDamage {
			t.Fatalf("%s vs %s: step %q, want the one combat damage step", tc.mine, tc.theirs, g.Turn.Step)
		}
		if onBattlefield(g, a) || onBattlefield(g, b) {
			t.Fatalf("%s vs %s: both should have died together", tc.mine, tc.theirs)
		}
	}
}

// Unblocked, an alpha striker has no creature after it in a pairing, so no
// first-strike step exists.
func TestAlphaStrikeUnblockedIsNoFirstStrike(t *testing.T) {
	g := newActiveGame(t)
	a := pushDamageStepCreature(g, g.Seats[0], "Aardvark", 2, 2, KeywordAlphaStrike)
	declareAttacks(t, g, a)
	if _, err := g.AdvanceStep(); err != nil {
		t.Fatalf("AdvanceStep: %v", err)
	}
	if g.Turn.Step != StepCombatDamage {
		t.Fatalf("step %q, want the one combat damage step", g.Turn.Step)
	}
}
