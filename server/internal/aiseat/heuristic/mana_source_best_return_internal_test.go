package heuristic

import "testing"

// Tests for #8365's Config.ManaSourceKeepsBestReturn (mana_source_wait.go).

const (
	seerBestWindow = "judged-d6f6d9fa-2342-s1"
	seerReturnRow  = "Atzocan Seer: Sacrifice this creature: Return target Dinosaur card from your graveyard to your hand. targeting "
)

// TestAWeakerReturnWaitsBesideAHeldBetterOne pins data100's window: Apex
// Altisaur's return is held for want of mana, so Sunfrill Imitator's
// return, castable now, waits with it. Off, the Seer goes for the Imitator.
func TestAWeakerReturnWaitsBesideAHeldBetterOne(t *testing.T) {
	in := loadStrengthPosition(t, seerBestWindow)
	if got := spareRockChose(t, in, DefaultConfig()); got == seerReturnRow+"Sunfrill Imitator" || got == seerReturnRow+"Runic Armasaur" {
		t.Errorf("chose %q, want the pass or the Altisaur's return", got)
	}
	off := DefaultConfig()
	off.ManaSourceKeepsBestReturn = false
	if got := spareRockChose(t, in, off); got != seerReturnRow+"Sunfrill Imitator" {
		t.Errorf("switch off: chose %q, want the old Sunfrill Imitator return", got)
	}
}

// TestTheOnlyReturnIsStillTakenWhenUsable: with the Altisaur gone from the
// graveyard, nothing better waits, and the usable return is taken as before.
func TestTheOnlyReturnIsStillTakenWhenUsable(t *testing.T) {
	in := loadStrengthPosition(t, seerBestWindow)
	kept := in.Moves[:0]
	for _, m := range in.Moves {
		if m.Label != seerReturnRow+"Apex Altisaur" {
			kept = append(kept, m)
		}
	}
	in.Moves = kept
	if got := spareRockChose(t, in, DefaultConfig()); got != seerReturnRow+"Sunfrill Imitator" {
		t.Errorf("chose %q, want the Sunfrill Imitator return", got)
	}
}
