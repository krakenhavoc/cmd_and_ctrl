package testsi

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// TestInitiativeOutsideWhenThisEntersDeclareIt (#8338): the four cards
// that take the initiative outside WhenThisEntersYouTakeTheInitiative
// declare it where they take it, so the bot prices it: Loot Dispute on
// its enters row (crown_cast.go), the two sorceries on the card and
// Dungeoneer's Pack on its activated row (initiative_rows.go).
func TestInitiativeOutsideWhenThisEntersDeclareIt(t *testing.T) {
	lookup := func(name, oracle string) (effects.Spec, bool) {
		s, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not in the catalog", name)
		}
		return s, ok
	}
	if s, ok := lookup("Loot Dispute", "7c885698-69f2-44b5-abfe-9a2833822794"); ok {
		n := 0
		for _, r := range s.Triggered {
			if r.Purpose.TakesInitiative {
				n++
			}
		}
		if n != 1 {
			t.Errorf("Loot Dispute declares TakesInitiative on %d triggered rows, want 1 (its enters row)", n)
		}
	}
	for _, c := range []struct{ name, oracle string }{
		{"From the Catacombs", "cc21b29f-2d1a-4769-9b65-f92bd2ca1cc8"},
		{"Explore the Underdark", "13bad22a-6ba3-4197-8658-e47049a1cf1f"},
	} {
		if s, ok := lookup(c.name, c.oracle); ok && !s.Purpose.TakesInitiative {
			t.Errorf("%s declares %+v, want TakesInitiative on the card", c.name, s.Purpose)
		}
	}
	if s, ok := lookup("Dungeoneer's Pack", "c66976d3-57f1-4c48-ada0-d74081f1699a"); ok {
		if len(s.Activated) != 1 || !s.Activated[0].Purpose.TakesInitiative {
			t.Errorf("Dungeoneer's Pack's activated row does not declare TakesInitiative")
		}
	}
}
