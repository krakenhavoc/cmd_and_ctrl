package heuristic

import (
	"context"
	"strings"
	"testing"
)

// TestPreventShieldIsNotGivenToAnOpponent is #7448's window
// judged-17b51a55-1393-s1 (#3615 judged43): in its own upkeep with nothing
// coming, Elvish Healer's "prevent the next 1 damage that would be dealt
// to any target" went on heuristic0's Vein Ripper, priced as harm by the
// Ripper's threat. With Config.PreventShieldsHelpPick the bot gives no
// opponent the shield; off, it does again.
func TestPreventShieldIsNotGivenToAnOpponent(t *testing.T) {
	in := loadStrengthInput(t, "judged-17b51a55-1393-s1")
	pick := func(cfg Config) string {
		d, err := NewWithConfig(cfg).Decide(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		return in.Moves[d.Index].Label
	}
	shieldsOpponent := func(label string) bool {
		if !strings.HasPrefix(label, "Elvish Healer:") {
			return false
		}
		for _, own := range []string{"targeting Hagra Sharpshooter", "targeting Elvish Healer"} {
			if strings.HasSuffix(label, own) {
				return false
			}
		}
		return true
	}
	if got := pick(DefaultConfig()); shieldsOpponent(got) {
		t.Errorf("chose %q, want no shield for an opponent", got)
	}
	off := DefaultConfig()
	off.PreventShieldsHelpPick = false
	if got := pick(off); !strings.HasSuffix(got, "targeting Vein Ripper") {
		t.Errorf("switch off: chose %q, want the shield on Vein Ripper, as before", got)
	}
}

// TestPreventShieldLabel: only a row that prevents damage dealt to its
// target, and does nothing else, is read as a shield.
func TestPreventShieldLabel(t *testing.T) {
	for label, want := range map[string]bool{
		"{T}: Prevent the next 1 damage that would be dealt to any target this turn. If it's a green creature, prevent the next 2 damage instead.": true,
		"{W}: Prevent the next 1 damage that would be dealt to target creature this turn.":                                                         true,
		"{T}: Prevent all damage that would be dealt to target creature this turn.":                                                                true,
		"{T}: Prevent all combat damage that would be dealt by target creature this turn.":                                                         false,
		"{T}: This creature deals 1 damage to any target.":                                                                                         false,
		"{1}: Prevent the next 1 damage that would be dealt to any target this turn. Draw a card.":                                                 false,
	} {
		if got := preventShieldLabel(label); got != want {
			t.Errorf("%q: %v, want %v", label, got, want)
		}
	}
}
