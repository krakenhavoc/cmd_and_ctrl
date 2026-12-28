package botarena

import (
	"os"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TestStandardArenaDecksMeetTheStandardBar holds the arena's 60-card
// decks (#9506) to the shipped Standard decks' offline bar: sixty
// cards, at most four of a name but basics (CR 100.2a), every non-basic
// card registered under its name and graded full, an id no picker deck
// uses, and, for the Boros deck, two colours of mana with some duals.
func TestStandardArenaDecksMeetTheStandardBar(t *testing.T) {
	for _, d := range StandardArenaDecks {
		t.Run(d.ID, func(t *testing.T) {
			if d.Format != game.FormatStandard {
				t.Errorf("format %q, want standard", d.Format)
			}
			if _, ok := decks.Lookup(d.ID); ok {
				t.Errorf("id %q is also a picker deck", d.ID)
			}
			if _, ok := wideDeck(d.ID); ok {
				t.Errorf("id %q is also a wide deck", d.ID)
			}
			if got := d.Size(); got != 60 {
				t.Errorf("%d cards, want 60", got)
			}
			lands, duals := 0, 0
			colours := map[rune]bool{}
			for _, c := range d.Mainboard {
				for _, r := range c.Identity {
					colours[r] = true
				}
				if c.Basic {
					lands += c.Count
					continue
				}
				if c.Count > 4 {
					t.Errorf("%s: %d copies", c.Name, c.Count)
				}
				spec, ok := effects.Lookup(c.OracleID)
				switch {
				case !ok:
					t.Errorf("%s: no registered effects.Spec for %s", c.Name, c.OracleID)
					continue
				case spec.Name != c.Name:
					t.Errorf("%s: the catalog calls %s %s", c.Name, c.OracleID, spec.Name)
				case spec.Completeness != effects.CompletenessFull:
					t.Errorf("%s: graded %s, not full", c.Name, spec.Completeness)
				}
				if isArenaDual(c.Name) {
					lands += c.Count
					duals += c.Count
				}
			}
			if len(colours) != 2 {
				t.Errorf("%d colours, want 2", len(colours))
			}
			if lands < 23 || lands > 25 || duals < 4 {
				t.Errorf("%d lands (%d duals), want about 24 with a few duals", lands, duals)
			}
		})
	}
}

func isArenaDual(name string) bool {
	switch name {
	case "Sacred Foundry", "Inspiring Vantage", "Wind-Scarred Crag":
		return true
	}
	return false
}

// TestStandardArenaDecksLoadFromDump deals each arena Standard deck
// through CuratedDeck against a real dump: every name resolves to its
// declared oracle ID and deck.Validate passes, Standard legality
// included. Gated on CMDCTRL_SCRYFALL_DUMP.
func TestStandardArenaDecksLoadFromDump(t *testing.T) {
	path := os.Getenv("CMDCTRL_SCRYFALL_DUMP")
	if path == "" {
		t.Skip("set CMDCTRL_SCRYFALL_DUMP to run against the real dump")
	}
	idx := cards.NewIndex()
	if _, err := idx.Load(path); err != nil {
		t.Fatalf("load %s: %v", path, err)
	}
	for _, d := range StandardArenaDecks {
		got, err := CuratedDeck(idx, d.ID)
		if err != nil {
			t.Errorf("%s: %v", d.ID, err)
			continue
		}
		if len(got) != 60 {
			t.Errorf("%s: dealt %d cards", d.ID, len(got))
		}
	}
}
