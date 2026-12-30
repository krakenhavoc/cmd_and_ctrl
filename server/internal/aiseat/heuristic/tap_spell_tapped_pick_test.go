package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// tap_spell_tapped_pick_test.go is #9479's last case: with PriceTapSpells off,
// a spell that only taps and draws nothing (Downpour) is not cast at an
// opposing creature that is already tapped (wasted_targets.go).

func wastedOff() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.PriceWastedTargets = false })
}

// Only a tapped creature to tap: the spell is held.
func TestATapOnlySpellIsHeldAtATappedCreature9479(t *testing.T) {
	done := creature(cardID(11), 1, "Tapped Giant", 9, 9, tapped())
	for _, step := range []string{"begin_combat", "precombat_main"} {
		active := 1
		if step == "precombat_main" {
			active = 0
		}
		in := tapSpellInput(t, active, step, 0, duelAt(8), []protocol.CardView{done}, cardID(11))
		if got := decide(t, heuristic.New(), in).Index; got != 0 {
			t.Errorf("%s: chose move %d, want the pass", step, got)
		}
		if v := moveValue(t, heuristic.New(), in, 1); v > 0 {
			t.Errorf("%s: the tap of a tapped creature is worth %.2f, want nothing", step, v)
		}
		if got := decide(t, wastedOff(), in).Index; got != 1 {
			t.Errorf("%s: with PriceWastedTargets off chose move %d, want the cast", step, got)
		}
	}
}

// Beside an untapped attacker, it goes at the untapped one.
func TestATapOnlySpellPicksTheUntappedCreature9479(t *testing.T) {
	giant := creature(cardID(10), 1, "Hill Giant", 5, 5)
	done := creature(cardID(11), 1, "Tapped Giant", 9, 9, tapped())
	in := tapSpellInput(t, 1, "begin_combat", 0, duelAt(8), []protocol.CardView{giant, done}, cardID(11), cardID(10))
	if got := decide(t, heuristic.New(), in).Index; got != 2 {
		t.Errorf("chose move %d, want the tap of the untapped giant (2)", got)
	}
	if got := decide(t, wastedOff(), in).Index; got != 1 {
		t.Errorf("with PriceWastedTargets off chose move %d, want the tapped 9/9 (1)", got)
	}
}

// A cantrip keeps its removal price at a tapped creature, and so does an
// untapped pick.
func TestATapSpellThatDrawsKeepsItsPrice9479(t *testing.T) {
	done := creature(cardID(11), 1, "Tapped Giant", 9, 9, tapped())
	in := tapSpellInput(t, 1, "begin_combat", 1, duelAt(8), []protocol.CardView{done}, cardID(11))
	on, off := moveValue(t, heuristic.New(), in, 1), moveValue(t, wastedOff(), in, 1)
	if on != off {
		t.Errorf("the cantrip at a tapped creature is %.2f, %.2f with PriceWastedTargets off; want the same", on, off)
	}
	giant := creature(cardID(10), 1, "Hill Giant", 5, 5)
	in = tapSpellInput(t, 1, "begin_combat", 0, duelAt(8), []protocol.CardView{giant}, cardID(10))
	if on, off := moveValue(t, heuristic.New(), in, 1), moveValue(t, wastedOff(), in, 1); on != off || on < 1 {
		t.Errorf("the tap of an untapped giant is %.2f, %.2f with PriceWastedTargets off; want the same removal price", on, off)
	}
}
