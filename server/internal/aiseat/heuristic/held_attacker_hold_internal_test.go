package heuristic

import (
	"strings"
	"testing"
)

// held_attacker_hold_internal_test.go, #10335: judged157's window. On 10
// life, Steelburr Champion (6/6) attacks the bot, whose untapped Kynaios and
// Tiro of Meletis (2/8) blocks it and lives, with Path to Exile held.

const heldAttackerPos = "../suite/testdata/strength/judged-783ea7d2-1548-s1.json.gz"

func TestPathIsKeptFromAnAttackerKynaiosHolds(t *testing.T) {
	in := loadTestdataInput(t, heldAttackerPos)
	if got := decideLabel(t, DefaultConfig(), in); got != "Pass priority" {
		t.Errorf("chose %q, want to keep Path while Kynaios and Tiro holds the Champion", got)
	}
	off := DefaultConfig()
	off.HeldAttackerKeepsRemoval = false
	if got := decideLabel(t, off, in); got != "Cast Path to Exile targeting Steelburr Champion" {
		t.Errorf("switch off: chose %q, want the logged Path at the Champion", got)
	}
}

// Without a creature that lives through the block, the attacker still lets
// Path go.
func TestAnAttackerNothingHoldsStillReleasesPath(t *testing.T) {
	in := loadTestdataInput(t, heldAttackerPos)
	for i := range in.View.Battlefield.Cards {
		if c := &in.View.Battlefield.Cards[i]; c.Name == "Kynaios and Tiro of Meletis" {
			c.Tapped = true
		}
	}
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	for _, c := range in.View.Battlefield.Cards {
		if c.Name == "Steelburr Champion" && st.heldAttackers()[c.InstanceID] {
			t.Errorf("Steelburr Champion held with Kynaios and Tiro tapped (Selvala, 2/4, dies blocking it)")
		}
	}
	if got := decideLabel(t, DefaultConfig(), in); !strings.HasPrefix(got, "Cast Path to Exile targeting Steelburr Champion") {
		t.Errorf("chose %q, want Path at the Champion as before", got)
	}
}
