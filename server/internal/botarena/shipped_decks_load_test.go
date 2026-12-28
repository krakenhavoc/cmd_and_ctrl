package botarena

import (
	"os"
	"sort"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"
)

// shippedDecks is every deck the repository ships, each once: the
// registry (the bot picker and prebuilt decks), the two tutorial decks,
// and the arena's precon and wide decks.
func shippedDecks() []decks.Deck {
	seen := map[string]bool{}
	var out []decks.Deck
	add := func(ds ...decks.Deck) {
		for _, d := range ds {
			if !seen[d.ID] {
				seen[d.ID] = true
				out = append(out, d)
			}
		}
	}
	add(decks.Every()...)
	add(decks.TutorialPlayer(), decks.TutorialBot())
	add(PreconDecks()...)
	add(WideDecks()...)
	add(StandardArenaDecks...)
	sort.Slice(out, func(a, b int) bool { return out[a].ID < out[b].ID })
	return out
}

// TestEveryShippedDeckLoadsFromDump loads every shipped deck through
// Deck.Load (resolve, the declared oracle IDs, deck.Validate) against a
// real Scryfall dump, with no flattening of the dump first, and fails
// on each that does not load or loses a card (#8282, #8261, #8271).
// Gated on CMDCTRL_SCRYFALL_DUMP; run it with the work/s82-cards dump
// the routines deal from.
func TestEveryShippedDeckLoadsFromDump(t *testing.T) {
	path := os.Getenv("CMDCTRL_SCRYFALL_DUMP")
	if path == "" {
		t.Skip("set CMDCTRL_SCRYFALL_DUMP to run against the real dump")
	}
	idx := cards.NewIndex()
	if _, err := idx.Load(path); err != nil {
		t.Fatalf("load %s: %v", path, err)
	}
	all := shippedDecks()
	failed := 0
	for _, d := range all {
		list, err := d.Load(idx)
		if err != nil {
			failed++
			t.Errorf("%s: %v", d.ID, err)
			continue
		}
		if got, want := len(list.Commanders)+len(list.Mainboard), d.Size(); got != want {
			failed++
			t.Errorf("%s: resolved %d cards, the deck lists %d", d.ID, got, want)
		}
	}
	t.Logf("%d shipped decks, %d failed", len(all), failed)
}
