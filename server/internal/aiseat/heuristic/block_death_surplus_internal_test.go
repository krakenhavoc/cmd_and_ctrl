package heuristic

import "testing"

// block_death_surplus_internal_test.go pins #7723's
// Config.BlockDeathSurplus on judged-c4dd01c6-1379-s0: at 34 life,
// under the bot's own Butcher of Malakir, Sakashima (7/6) and
// Wanderbrine Rootcutters attack, and the bot's 1/1 Vampire token can
// chump either.

const butcherWindow = "judged-c4dd01c6-1379-s0"

func TestATokenChumpsWhenItsDeathPaysMore(t *testing.T) {
	in := loadStrengthPosition(t, butcherWindow)
	if got := blockChose(t, DefaultConfig(), in); got == "No blocks" {
		t.Errorf("chose No blocks: the Vampire's death makes each opponent sacrifice, worth more than the token")
	}
	off := DefaultConfig()
	off.BlockDeathSurplus = false
	if got := blockChose(t, off, in); got != "No blocks" {
		t.Errorf("switch off: chose %q; the test no longer shows the dropped surplus", got)
	}
}

// TestOnlyATokensDeathPaysASurplus: a card and a commander keep the
// floor, and a token worth more than the payoff is still charged what is
// left.
func TestOnlyATokensDeathPaysASurplus(t *testing.T) {
	in := loadStrengthPosition(t, butcherWindow)
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	seen := 0
	for _, c := range st.bf {
		if c.Controller != st.me || !isCreature(c) || c.Name == "Butcher of Malakir" {
			continue
		}
		l := p.blockerLoss(st, c)
		credit := p.ownDeathCredit(st, c)
		if credit <= l {
			t.Fatalf("%s: credit %.2f is not above its loss %.2f; the board no longer shows a surplus", c.Name, credit, l)
		}
		got := p.netDeathLoss(c, l, credit)
		switch c.Name {
		case "Vampire":
			seen++
			if want := l - credit; got != want {
				t.Errorf("Vampire token: net %.2f, want the surplus %.2f", got, want)
			}
			// A token dearer than the payoff is charged the difference.
			if big := p.netDeathLoss(c, credit+3, credit); big != 3 {
				t.Errorf("a token worth 3 more than its payoff nets %.2f, want 3", big)
			}
		case "Yuriko, the Tiger's Shadow", "Ingenious Infiltrator":
			seen++
			if got != 0 {
				t.Errorf("%s (not a token) nets %.2f, want the floor 0", c.Name, got)
			}
		}
	}
	if seen != 3 {
		t.Fatalf("found %d of the three creatures", seen)
	}
}
