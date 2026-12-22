package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// TestBindToSecrecyDeclaresToHand is #7071's "(or into hand)" item:
// Bind to Secrecy's second mode conjures a duplicate of an opponent's
// graveyard creature card into its caster's hand, and declares the pick
// with effects.ToHandTarget, so the bot prices the card it gets rather
// than the flat price of an opponent's graveyard card. The counter mode
// declares nothing of the kind.
func TestBindToSecrecyDeclaresToHand(t *testing.T) {
	s, ok := effects.Lookup("d93fef14-c821-4a65-9e84-f268f777737f")
	if !ok || s.Name != "Bind to Secrecy" {
		t.Fatalf("Bind to Secrecy is not in the catalog under its oracle id")
	}
	if s.Modes == nil || len(s.Modes.Options) != 2 {
		t.Fatalf("Bind to Secrecy: want two modes, got %+v", s.Modes)
	}
	toHand := func(i int) bool {
		for _, e := range s.Modes.Options[i].Purpose.Targets.List() {
			if e.Slot == 0 && e.ToHand {
				return true
			}
		}
		return false
	}
	if !toHand(1) {
		t.Errorf("the conjure mode's slot 0 does not declare ToHand: %+v", s.Modes.Options[1].Purpose.Targets.List())
	}
	if toHand(0) {
		t.Errorf("the counter mode declares ToHand")
	}
}
