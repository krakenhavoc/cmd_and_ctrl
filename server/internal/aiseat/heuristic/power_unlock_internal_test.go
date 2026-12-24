package heuristic

import "testing"

// power_unlock_internal_test.go is #7380 (judged36's
// judged-ee4b6db0-987-s0, recaptured from seed 951908 as
// judged-2f651eeb-987-s0): dsc-jump-scare's round 6 beginning of
// combat, Fight Rigging's +1/+1 counter for Zimone 4/4 or Fear of Sleep
// Paralysis 6/6. The frozen view carries the power check #7380
// declares.
func TestFightRiggingGrowsTheCreatureToSeven(t *testing.T) {
	in := loadStrengthPosition(t, "judged-2f651eeb-987-s0")
	const fear = "target creature you control targeting Fear of Sleep Paralysis"
	if got := decidedLabel(t, DefaultConfig(), in); got != fear {
		t.Errorf("on: chose %q, want the 6/6 to 7", got)
	}
	off := DefaultConfig()
	off.PowerUnlockPicks = false
	// #7618: a flier's body also outranks Zimone's, so back that out too.
	off.PriceCounterHosts = false
	if got := decidedLabel(t, off, in); got == fear {
		t.Errorf("off: chose %q, want the old first pick; the test no longer shows the switch", got)
	}
}

// TestFightRiggingKeepsItsPickWhenSevenIsMet is the control: with a 7/7
// already on the board the check is met whatever the pick, and the
// pick is priced as before.
func TestFightRiggingKeepsItsPickWhenSevenIsMet(t *testing.T) {
	in := loadStrengthPosition(t, "judged-2f651eeb-987-s0")
	cards := in.View.Battlefield.Cards
	for i := range cards {
		if cards[i].Name == "Fear of Sleep Paralysis" {
			cards[i].Power = 7
		}
	}
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	if _, ok := p.powerUnlockPickValue(st, &in.View.PendingChoices[0], nil); ok {
		t.Error("priced the pick by the check with a 7/7 already out")
	}
}
