package heuristic

import "testing"

// become_copy_test.go is #7315's Config.PriceBecomeCopyPicks
// (copy_pick.go), from #3615 judged31.

// TestSunfrillImitatorCopiesTheAvatar pins judged-7edad8b7-2084-s0:
// Sunfrill Imitator attacks into an empty board and becomes a copy of
// another Dinosaur the bot controls. With the switch it copies Wakening
// Sun's Avatar (7/7) over Ripjaw Raptor (4/5) and the legendary Pantlaza;
// without it every candidate kept the flat price and the first offer,
// Ripjaw Raptor, won.
func TestSunfrillImitatorCopiesTheAvatar(t *testing.T) {
	const id = "judged-7edad8b7-2084-s0"
	const pick = "another target Dinosaur you control targeting "
	if got := pickedLabel(t, DefaultConfig(), id); got != pick+"Wakening Sun's Avatar" {
		t.Fatalf("with PriceBecomeCopyPicks the Imitator copied %q, want the Avatar", got)
	}
	off := DefaultConfig()
	off.PriceBecomeCopyPicks = false
	if got := pickedLabel(t, off, id); got != pick+"Ripjaw Raptor" {
		t.Fatalf("without PriceBecomeCopyPicks the Imitator copied %q, want Ripjaw Raptor (the window as played)", got)
	}
}

// TestBecomeCopyWording: the source-becomes-a-copy wording is read; a
// token copy stays #7286's, and other "copy" wording is not a pick of
// either kind.
func TestBecomeCopyWording(t *testing.T) {
	for text, want := range map[string]bool{
		"sunfrill imitator — become a copy of another target dinosaur you control": true,
		"this creature becomes a copy of target creature you control":              true,
		"create a token that's a copy of target creature you control":              false,
		"copy target instant or sorcery spell":                                     false,
	} {
		if got := becomeCopyText(text); got != want {
			t.Errorf("%q: got %v, want %v", text, got, want)
		}
	}
}
