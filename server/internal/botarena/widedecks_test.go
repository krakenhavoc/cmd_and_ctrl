package botarena

import (
	"os"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"
)

// widedecks_test.go holds the wide tables' decks (widedecks.go) to the
// curated catalog's per-deck rules, offline: a hundred cards, singleton
// apart from basics, every card inside the commander's colour identity,
// every non-basic card registered in the effects catalog, and every
// table's deck a registered wide deck that no picker deck shares an id
// with. TestWideDecksLoadFromDump runs the full deck.Validate against a
// real dump.

func TestWideDecksAreLegalCatalogDecks(t *testing.T) {
	if len(WideStrengthTables) == 0 {
		t.Fatal("no wide tables")
	}
	seen := map[string]bool{}
	for _, d := range WideDecks() {
		if seen[d.ID] {
			t.Errorf("%s: registered twice", d.ID)
		}
		seen[d.ID] = true
		if _, ok := decks.Lookup(d.ID); ok {
			t.Errorf("%s: a picker deck has the same id", d.ID)
		}
		if n := d.Size(); n != 100 {
			t.Errorf("%s: %d cards, want 100", d.ID, n)
		}
		if !subsetOf(d.Commander.Identity, d.Identity) || d.Commander.Identity != d.Identity {
			t.Errorf("%s: commander identity %q, deck %q", d.ID, d.Commander.Identity, d.Identity)
		}
		names := map[string]bool{}
		for _, c := range d.Cards() {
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
	for i, table := range WideStrengthTables {
		if len(table) != 4 {
			t.Errorf("wide table %d has %d decks", i, len(table))
		}
		for _, id := range table {
			if _, ok := wideDeck(id); !ok {
				t.Errorf("wide table %d: %q is not a wide deck", i, id)
			}
		}
	}
	for _, table := range DefaultStrengthTables {
		for _, id := range table {
			if _, ok := wideDeck(id); ok {
				t.Errorf("curated table holds wide deck %q", id)
			}
		}
	}
}

// TestWideDecksLoadFromDump deals every wide deck from a real Scryfall
// dump: the name resolves, to the oracle ID declared, and the list
// passes deck.Validate. Gated on CMDCTRL_SCRYFALL_DUMP.
func TestWideDecksLoadFromDump(t *testing.T) {
	path := os.Getenv("CMDCTRL_SCRYFALL_DUMP")
	if path == "" {
		t.Skip("set CMDCTRL_SCRYFALL_DUMP to run against the real dump")
	}
	idx := cards.NewIndex()
	if _, err := idx.Load(path); err != nil {
		t.Fatalf("load %s: %v", path, err)
	}
	for _, d := range WideDecks() {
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

func subsetOf(sub, of string) bool {
	for _, r := range sub {
		if !strings.ContainsRune(of, r) {
			return false
		}
	}
	return true
}
