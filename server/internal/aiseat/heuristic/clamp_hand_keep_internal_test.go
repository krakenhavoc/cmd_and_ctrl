package heuristic

import (
	"strings"
	"testing"
)

// clamp_hand_keep_internal_test.go, #8349: judged82's Frantic Search
// discard (seed 8282100, round 7), with Triton Shorestalker, a 1/1, on the
// bot's battlefield.

func TestFranticSearchKeepsSkullclampBesideAOneOne(t *testing.T) {
	in := loadStrengthPosition(t, "judged-a6d0087b-1341-s2")
	if got := decideLabel(t, DefaultConfig(), in); strings.Contains(got, "Skullclamp") {
		t.Errorf("chose %q, want Skullclamp kept", got)
	}
	off := DefaultConfig()
	off.ClampHandKeepsDraws = false
	if got := decideLabel(t, off, in); !strings.Contains(got, "Skullclamp") {
		t.Errorf("switch off: chose %q, want Skullclamp thrown as logged", got)
	}
}

// With no creature on its side that the clamp kills, the clamp in hand is
// its card, as before.
func TestClampInHandIsItsCardWithNothingToKill(t *testing.T) {
	in := loadStrengthPosition(t, "judged-a6d0087b-1341-s2")
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	off := DefaultConfig()
	off.ClampHandKeepsDraws = false
	for _, c := range st.mine {
		if c.Name != "Skullclamp" {
			continue
		}
		with, without := st.handKeepValue(p.cfg, c), st.handKeepValue(off, c)
		if with <= without {
			t.Fatalf("with a 1/1 to kill: kept at %.2f, not above %.2f", with, without)
		}
		for _, o := range st.bf {
			if o.Controller == st.me && o.Toughness == 1 {
				o.Toughness = 2
			}
		}
		if got := st.handKeepValue(p.cfg, c); got != without {
			t.Errorf("with no X/1: kept at %.2f, want its card's %.2f", got, without)
		}
		return
	}
	t.Fatal("no Skullclamp in hand")
}
