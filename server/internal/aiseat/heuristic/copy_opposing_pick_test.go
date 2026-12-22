package heuristic

import "testing"

func TestTokenCopiesOfTargetReadsTheWording(t *testing.T) {
	for text, want := range map[string]int{
		"create two tokens that are copies of target permanent an opponent controls. they gain haste.": 2,
		"create a token that's a copy of target creature.":                                             1,
		"create a tapped token that's a copy of up to one other target nontoken creature you control":  1,
		"create three tokens that are copies of target artifact":                                       3,
		// The copy is of something else; the target is not copied.
		"destroy target creature. create a token that's a copy of this creature.":  0,
		"exile two target cards. create a token that's a copy of target creature.": 1,
		"copy target instant or sorcery spell an opponent controls twice.":         0,
		"target permanent an opponent controls":                                    0,
	} {
		if got := tokenCopiesOfTarget(text); got != want {
			t.Errorf("tokenCopiesOfTarget(%q) = %d, want %d", text, got, want)
		}
	}
}
