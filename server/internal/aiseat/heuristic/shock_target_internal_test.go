package heuristic

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// shock_target_internal_test.go is #7378 (judged36's
// judged-f3b96acc-115-s0, recaptured from seed 951000 as
// judged-235f1f8a-115-s0): group-hug's turn 1, Hallowed Fountain asks
// for 2 life, and the only card the untapped mana pays for is Path to
// Exile with no creature on the table.
func TestShocklandPaysNoLifeForASpellWithNoTarget(t *testing.T) {
	in := loadStrengthPosition(t, "judged-235f1f8a-115-s0")
	if got := decidedLabel(t, DefaultConfig(), in); !strings.HasSuffix(got, "enter tapped") {
		t.Errorf("on: chose %q, want the Fountain tapped", got)
	}
	off := DefaultConfig()
	off.ShockSpellNeedsTarget = false
	if got := decidedLabel(t, off, in); !strings.HasSuffix(got, "pay 2 life") {
		t.Errorf("off: chose %q, want the old 2 life; the test no longer shows the switch", got)
	}
}

// TestShocklandStillPaysForATargetedSpell is the control: give Path to
// Exile a creature to exile and the Fountain is paid for again.
func TestShocklandStillPaysForATargetedSpell(t *testing.T) {
	in := loadStrengthPosition(t, "judged-235f1f8a-115-s0")
	for si := range in.View.Seats {
		hand := in.View.Seats[si].Hand.Cards
		for i := range hand {
			if hand[i].Name == "Path to Exile" {
				hand[i].LegalTargets = &protocol.LegalTargetsView{Min: 1, Max: 1, Cards: []string{"some-creature"}}
			}
		}
	}
	if got := decidedLabel(t, DefaultConfig(), in); !strings.HasSuffix(got, "pay 2 life") {
		t.Errorf("chose %q, want the 2 life for a Path with a target", got)
	}
}
