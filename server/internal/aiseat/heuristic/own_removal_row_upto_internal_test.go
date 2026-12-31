package heuristic

import "testing"

// removalRowUpToNLabel (#10345) reads "destroy up to N target" and
// "exile up to N target" for any N, and not a row that returns.
func TestRemovalRowUpToNLabel(t *testing.T) {
	for label, want := range map[string]bool{
		"−11: Destroy up to six target nonland permanents, then create six 2/2 green Cat Warrior creature tokens with forestwalk.": true,
		"{T}: Exile up to two target creatures.":                                                  true,
		"{X}, {T}: Destroy up to X target artifacts.":                                             true,
		"Sacrifice this enchantment: Destroy target artifact or enchantment.":                     false, // removalRowLabel's
		"−3: Return up to two target land cards from your graveyard to the battlefield.":          false,
		"{2}: Exile up to two target creatures you control, then return them to the battlefield.": false,
		"+1: Up to two target creatures each get +1/+1 until end of turn.":                        false,
		"{T}: Destroy up to six nonland permanents.":                                              false,
	} {
		if got := removalRowUpToNLabel(label); got != want {
			t.Errorf("removalRowUpToNLabel(%q) = %v, want %v", label, got, want)
		}
	}
}
