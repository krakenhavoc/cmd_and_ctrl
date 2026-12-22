package heuristic

import "testing"

// TestGearhulkDestroysWhatItCan pins #3615 judged23's
// judged-f94b2687-1558-s3: Noxious Gearhulk's enters trigger ("destroy
// another target creature") went to Heliod, Sun-Crowned, which is
// indestructible, so it destroyed nothing and gained no life. With
// Config.DestroyAnotherOnly the label is read as a destroy and nothing
// else, and PriceDestroyIndestructible drops Heliod from the pick.
func TestGearhulkDestroysWhatItCan(t *testing.T) {
	const id = "judged-f94b2687-1558-s3"
	const heliod = "another target creature targeting Heliod, Sun-Crowned"
	if got := pickedLabel(t, DefaultConfig(), id); got == heliod {
		t.Fatalf("with DestroyAnotherOnly Gearhulk still picked %q", got)
	}
	off := DefaultConfig()
	off.DestroyAnotherOnly = false
	if got := pickedLabel(t, off, id); got != heliod {
		t.Fatalf("without DestroyAnotherOnly Gearhulk picked %q, not Heliod: the test shows nothing", got)
	}
}

func TestDestroyOnlyLabelReadsDestroyAnother(t *testing.T) {
	on := DefaultConfig()
	off := DefaultConfig()
	off.DestroyAnotherOnly = false
	for _, c := range []struct {
		label   string
		on, off bool
	}{
		{"Noxious Gearhulk — destroy another target creature, gain life equal to its toughness", true, false},
		{"Acidic Slime — destroy target artifact, enchantment, or land", true, true},
		{"destroy another target creature, then return it to the battlefield", false, false},
		{"Fleshbag Marauder — each player sacrifices a creature", false, false},
	} {
		if got := destroyOnlyLabel(on, c.label); got != c.on {
			t.Errorf("on: destroyOnlyLabel(%q) = %v, want %v", c.label, got, c.on)
		}
		if got := destroyOnlyLabel(off, c.label); got != c.off {
			t.Errorf("off: destroyOnlyLabel(%q) = %v, want %v", c.label, got, c.off)
		}
	}
}
