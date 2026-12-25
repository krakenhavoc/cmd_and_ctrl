package legal

import "testing"

// TestUncountersReadsTheCardsText is #8126: only a clause that keeps the
// seat's spell from being countered counts, never a card's own "This
// spell can't be countered".
func TestUncountersReadsTheCardsText(t *testing.T) {
	for text, want := range map[string]bool{
		"Spells you control can't be countered this turn.":                                            true,
		"Target spell can't be countered.":                                                            true,
		"This spell can't be countered.\nTarget creature gains hexproof until end of turn.":           false,
		"Until your next turn, your life total can't change and you gain protection from everything.": false,
	} {
		if got := uncounters(text); got != want {
			t.Errorf("Uncounters(%q) = %v, want %v", text, got, want)
		}
	}
}
