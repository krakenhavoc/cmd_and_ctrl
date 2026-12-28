package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// tap_mode_internal_test.go pins Config.TapPicksReadChosenMode
// (tap_mode.go, #9596): a modal row's bullet that declares it only taps
// is priced by what the tap stops, and a bullet that declares nothing is
// left to the rest of the policy.
func TestTapModeValueReadsTheChosenBullet(t *testing.T) {
	koma := &protocol.ActivatedAbilityView{
		Label: "Sacrifice another Serpent: Choose one — Tap target permanent. Its activated abilities can't be activated this turn; or Koma gains indestructible until end of turn.",
		Modes: &protocol.ModeSpecView{Min: 1, Max: 1, Options: []protocol.ModeOptionView{
			{Label: "Tap target permanent. Its activated abilities can't be activated this turn.",
				Purpose: &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Taps: "tap"}}}},
			{Label: "Koma gains indestructible until end of turn."},
		}},
	}
	tapped := protocol.CardView{InstanceID: "opp-1", Name: "Giggling Skitterspike", Controller: "opp", TypeLine: "Artifact Creature — Toy", Power: 6, Toughness: 6, Tapped: true}
	st := &state{me: "me", bf: map[string]*protocol.CardView{tapped.InstanceID: &tapped}}
	picks := []targetRef{{Kind: "card", ID: tapped.InstanceID}}
	p := New()
	if v, ok := p.tapModeValue(st, koma, []int{0}, picks); !ok || v != 0 {
		t.Errorf("tap bullet at a tapped creature: %.2f, %v; want 0, true (it stops nothing)", v, ok)
	}
	for _, modes := range [][]int{{1}, nil, {0, 1}, {5}} {
		if _, ok := p.tapModeValue(st, koma, modes, picks); ok {
			t.Errorf("modes %v read as a tap bullet", modes)
		}
	}
	off := DefaultConfig()
	off.TapPicksReadChosenMode = false
	if _, ok := NewWithConfig(off).tapModeValue(st, koma, []int{0}, picks); ok {
		t.Error("TapPicksReadChosenMode off still read the bullet")
	}
}
