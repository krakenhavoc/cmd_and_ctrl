package heuristic

import "testing"

// TestFaceUpManaLabel9111 reads the mana a turn-face-up label names, and
// nothing for a cost that is not mana.
func TestFaceUpManaLabel9111(t *testing.T) {
	for label, want := range map[string]string{
		"Turn face up {1}{G} (megamorph, +1/+1 counter) Ainok Survivalist": "{1}{G}",
		"Turn face up {3}{U}{U} Body of Knowledge":                         "{3}{U}{U}",
		"Turn face up {X}{X} Walking Ballista for X=3":                     "{X}{X}",
		"Turn face up — pay 5 life":                                        "",
		"Turn face up Zombie Cutthroat":                                    "",
		"Unlock the left door":                                             "",
	} {
		if got := faceUpManaLabel(label); got != want {
			t.Errorf("%q: got %q, want %q", label, got, want)
		}
	}
}
