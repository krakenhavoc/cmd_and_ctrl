package coverage

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// TestCatalogNamesMatchTheirOracleFixture holds every catalog entry to its own
// oracle ID (#9655): the entry's Name must be the name of the card, or of a face
// of the card, whose checked-in Scryfall file is filed under that ID. Nine cards
// once carried a neighbour's ID, so each did what the neighbour says, and their
// own tests used the same wrong IDs. Fix the OracleID, not this test.
func TestCatalogNamesMatchTheirOracleFixture(t *testing.T) {
	have, err := LoadOracleFixture(OracleFixtureDir)
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, spec := range effects.All() {
		base, option, _ := strings.Cut(spec.OracleID, "#")
		if _, err := strconv.Atoi(option); option != "" && err != nil {
			continue // an option a card offers (Starting Town NPC's "Fetch Herbs"), not a face
		}
		card, ok := have[base]
		if !ok {
			continue // TestOracleFixtureCoversRegistry reports it
		}
		checked++
		names := append([]string{card.Name}, strings.Split(card.Name, " // ")...)
		for _, f := range card.AllFaces() {
			names = append(names, f.Name)
		}
		if !slices.Contains(names, spec.Name) {
			t.Errorf("%s is registered as %q, but that ID is %q", spec.OracleID, spec.Name, card.Name)
		}
	}
	if checked < 30000 {
		t.Errorf("only %d catalog names were checked", checked)
	}
}
