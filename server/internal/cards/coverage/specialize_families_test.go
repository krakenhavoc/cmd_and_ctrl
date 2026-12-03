package coverage

import (
	"os"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TestEverySpecializedCardIsACatalogCard: a specialize card specializes
// into a card the catalog runs (S7-07, #6479), or the specialized object
// would have no abilities. Each family names one card per color.
func TestEverySpecializedCardIsACatalogCard(t *testing.T) {
	for _, parent := range effects.SpecializeFamilyParents() {
		if _, ok := effects.Lookup(parent); !ok {
			t.Errorf("specialize family %s: the specialize card is not a catalog card", parent)
		}
		for _, color := range []string{"W", "U", "B", "R", "G"} {
			form, ok := game.SpecializedCardTemplate(parent, color)
			if !ok {
				t.Errorf("specialize family %s has no %s card", parent, color)
				continue
			}
			if _, ok := effects.Lookup(form.OracleID); !ok {
				t.Errorf("specialize family %s: %s (%s) is not a catalog card", parent, form.Name, form.OracleID)
			}
		}
	}
}

// TestSpecializeFamiliesMatchTheDump holds every specialized card's record
// to the dump (checkPrintedRecord) and every family to the rule its cards
// print: the specialized card of a color is the specialize card's colors
// plus that color, and of the specialize card's own color, its colors.
func TestSpecializeFamiliesMatchTheDump(t *testing.T) {
	path := os.Getenv("CMDCTRL_SCRYFALL_DUMP")
	if path == "" {
		t.Skip("CMDCTRL_SCRYFALL_DUMP unset; the specialize records are checked against the dump nightly")
	}
	idx := cards.NewIndex()
	if _, err := idx.Load(path); err != nil {
		t.Fatal(err)
	}
	for parent, recs := range effects.SpecializeRecords() {
		for _, r := range recs {
			checkPrintedRecord(t, idx, r)
		}
		id, err := uuid.Parse(parent)
		if err != nil {
			t.Errorf("specialize family %q: %v", parent, err)
			continue
		}
		p, ok := idx.FindByOracleID(id)
		if !ok {
			t.Logf("specialize card %s is not in this dump; skipped", parent)
			continue
		}
		for _, color := range []string{"W", "U", "B", "R", "G"} {
			form, _ := game.SpecializedCardTemplate(parent, color)
			want := append([]string(nil), p.Colors...)
			if !slices.Contains(want, color) {
				want = append(want, color)
			}
			got := append([]string(nil), form.Colors...)
			slices.Sort(want)
			slices.Sort(got)
			if !slices.Equal(got, want) {
				t.Errorf("%s: the %s card %s is %v, want %v", p.Name, color, form.Name, got, want)
			}
		}
	}
}
