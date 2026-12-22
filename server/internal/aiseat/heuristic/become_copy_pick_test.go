package heuristic

import "testing"

func TestBecomeCopyTextReadsWhatIsCopied(t *testing.T) {
	for text, want := range map[string]bool{
		"become a copy of another target dinosaur you control":                           true,
		"this creature becomes a copy of target creature.":                               true,
		"hulkling becomes a copy of up to one other target creature until end of turn":   true,
		"target artifact you control becomes a copy of another target artifact":          false,
		"becomes a copy of that card":                                                    false,
		"create a token that's a copy of target creature":                                false,
		"choose target creature you control. each other becomes a copy of that creature": false,
	} {
		if got := becomeCopyText(text); got != want {
			t.Errorf("becomeCopyText(%q) = %v, want %v", text, got, want)
		}
	}
}
