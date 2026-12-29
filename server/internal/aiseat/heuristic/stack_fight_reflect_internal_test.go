package heuristic

import (
	"testing"
)

const realityShiftTaunter = "Cast Reality Shift targeting Brash Taunter"

// TestRemovalStopsAReflectedFight is #10060's window (judged133, seed
// 13310103 round 8; seq 1405 in the replay on develop 86fd214c9): the
// dsc-endless-punishment seat's Brash Taunter fights the bot's 8/8 Hydra
// Omnivore with the bot at 9 life. Reality Shift exiles the Taunter, and
// the fight deals no damage. Off, the cast is held for Rakdos, Lord of
// Riots as before.
func TestRemovalStopsAReflectedFight(t *testing.T) {
	in := loadWindow(t, "10060-taunter-fight")
	if got := decideLabel(t, DefaultConfig(), in); got != realityShiftTaunter {
		t.Errorf("chose %q, want %q", got, realityShiftTaunter)
	}
	off := DefaultConfig()
	off.StackFightReflectAnswer = false
	if got := decideLabel(t, off, in); got != "Pass priority" {
		t.Errorf("switch off: chose %q, want Pass priority as before", got)
	}
}

// TestReflectedFightPricedOnlyWhileOnTheStack: with the fight gone from
// the stack nothing is credited, and Reality Shift stays held.
func TestReflectedFightPricedOnlyWhileOnTheStack(t *testing.T) {
	in := loadWindow(t, "10060-taunter-fight")
	items := in.View.StackItems[:0]
	for _, it := range in.View.StackItems {
		if it.Kind != "activated" {
			items = append(items, it)
		}
	}
	in.View.StackItems = items
	if got := decideLabel(t, DefaultConfig(), in); got == realityShiftTaunter {
		t.Errorf("chose %q with no fight on the stack", got)
	}
}

// TestReflectedFightCreditIsTheBotsShare: the credit is the bot's share of
// the Taunter controller's two live opponents, and a smaller Hydra
// reflects less.
func TestReflectedFightCreditIsTheBotsShare(t *testing.T) {
	in := loadWindow(t, "10060-taunter-fight")
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	at := -1
	for i := range in.Moves {
		if in.Moves[i].Label == realityShiftTaunter {
			at = i
		}
	}
	if at < 0 {
		t.Fatal("no Reality Shift at Brash Taunter in the window")
	}
	full := p.stoppedFightReflect(st, in.Moves[at])
	want := 0.5 * st.w.LifeCostValue(9, 8)
	if d := full - want; d > 1e-9 || d < -1e-9 {
		t.Errorf("credit %.3f, want half of LifeCostValue(9, 8) = %.3f", full, want)
	}
	for i := range in.View.Battlefield.Cards {
		if c := &in.View.Battlefield.Cards[i]; c.Name == "Hydra Omnivore" {
			c.Power = 2
		}
	}
	st = p.newState(in)
	if got, want := p.stoppedFightReflect(st, in.Moves[at]), 0.5*st.w.LifeCostValue(9, 2); got-want > 1e-9 || want-got > 1e-9 {
		t.Errorf("credit at a 2-power Hydra %.3f, want %.3f", got, want)
	}
}

// TestReflectedFightNeedsTheFighterGone: a destroy at the indestructible
// Taunter leaves the fight, so it is not credited.
func TestReflectedFightNeedsTheFighterGone(t *testing.T) {
	in := loadWindow(t, "10060-taunter-fight")
	for s := range in.View.Seats {
		hand := in.View.Seats[s].Hand.Cards
		for i := range hand {
			if c := &hand[i]; c.Name == "Reality Shift" && c.Purpose != nil {
				pv := *c.Purpose
				pv.RemovesByExile = false
				c.Purpose = &pv
			}
		}
	}
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	for _, m := range in.Moves {
		if m.Label == realityShiftTaunter {
			if got := p.stoppedFightReflect(st, m); got != 0 {
				t.Errorf("a destroy at the indestructible Taunter credited %.2f", got)
			}
			return
		}
	}
	t.Fatal("no Reality Shift at Brash Taunter in the window")
}
