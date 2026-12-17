package botarena

import (
	"os"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"
)

// precondecks_test.go holds the precon tables' decks (precondecks.go)
// to the wide decks' rules, offline: a hundred cards, singleton apart
// from basics, every card inside the commander's colour identity, every
// non-basic card registered in the effects catalog, and every table a
// set of registered precon decks whose ids no other deck shares.
// TestPreconDecksLoadFromDump runs the full deck.Validate on a dump.

func TestPreconDecksAreLegalCatalogDecks(t *testing.T) {
	if len(PreconStrengthTables) == 0 {
		t.Fatal("no precon tables")
	}
	seen := map[string]bool{}
	for _, d := range PreconDecks() {
		if seen[d.ID] {
			t.Errorf("%s: registered twice", d.ID)
		}
		seen[d.ID] = true
		if _, ok := decks.Lookup(d.ID); ok {
			t.Errorf("%s: a picker deck has the same id", d.ID)
		}
		if _, ok := wideDeck(d.ID); ok {
			t.Errorf("%s: a wide deck has the same id", d.ID)
		}
		if n := d.Size(); n != 100 {
			t.Errorf("%s: %d cards, want 100", d.ID, n)
		}
		if d.Commander.Identity != d.Identity {
			t.Errorf("%s: commander identity %q, deck %q", d.ID, d.Commander.Identity, d.Identity)
		}
		names := map[string]bool{d.Commander.Name: true}
		for _, c := range d.Mainboard {
			if !c.Basic && names[c.Name] {
				t.Errorf("%s: %s twice", d.ID, c.Name)
			}
			names[c.Name] = true
			if !c.Basic && c.Copies() != 1 {
				t.Errorf("%s: %d copies of %s", d.ID, c.Copies(), c.Name)
			}
			if !subsetOf(c.Identity, d.Identity) {
				t.Errorf("%s: %s is %q, outside %q", d.ID, c.Name, c.Identity, d.Identity)
			}
			if c.Basic {
				continue
			}
			if _, ok := effects.Lookup(c.OracleID); !ok {
				t.Errorf("%s: %s (%s) is not in the effects catalog", d.ID, c.Name, c.OracleID)
			}
		}
	}
	for i, table := range PreconStrengthTables {
		if len(table) != 4 {
			t.Errorf("precon table %d has %d decks", i, len(table))
		}
		for _, id := range table {
			if _, ok := preconDeck(id); !ok {
				t.Errorf("precon table %d: %q is not a precon deck", i, id)
			}
		}
	}
}

// TestPreconDecksLoadFromDump deals every precon deck from a real
// Scryfall dump through CuratedDeck. Gated on CMDCTRL_SCRYFALL_DUMP.
func TestPreconDecksLoadFromDump(t *testing.T) {
	path := os.Getenv("CMDCTRL_SCRYFALL_DUMP")
	if path == "" {
		t.Skip("set CMDCTRL_SCRYFALL_DUMP to run against the real dump")
	}
	idx := cards.NewIndex()
	if _, err := idx.Load(path); err != nil {
		t.Fatalf("load %s: %v", path, err)
	}
	for _, d := range PreconDecks() {
		got, err := CuratedDeck(idx, d.ID)
		if err != nil {
			t.Errorf("%s: %v", d.ID, err)
			continue
		}
		if len(got) != 100 {
			t.Errorf("%s: dealt %d cards", d.ID, len(got))
		}
	}
}
