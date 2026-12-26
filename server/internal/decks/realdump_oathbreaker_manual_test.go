package decks

import (
	"os"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TestRealDumpOathbreakerDecksAreLegal is the Oathbreaker half of
// realdump_manual_test.go, gated on CMDCTRL_SCRYFALL_DUMP:
//
//	CMDCTRL_SCRYFALL_DUMP=data/scryfall/default-cards.json \
//	  go test ./internal/decks/ -run RealDumpOathbreaker -v
//
// It is the only check of the card pool: Load runs deck.Validate, which
// reads legalities.oathbreaker, the format's banned list as Scryfall
// carries it (ADR 0249).
func TestRealDumpOathbreakerDecksAreLegal(t *testing.T) {
	path := os.Getenv("CMDCTRL_SCRYFALL_DUMP")
	if path == "" {
		t.Skip("set CMDCTRL_SCRYFALL_DUMP to run against the real dump")
	}
	idx := cards.NewIndex()
	if _, err := idx.Load(path); err != nil {
		t.Fatalf("Load: %v", err)
	}
	for _, d := range In(game.FormatOathbreaker) {
		t.Run(d.ID, func(t *testing.T) {
			list, err := d.Load(idx)
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if len(list.Commanders) != 2 {
				t.Errorf("resolved %d command-zone cards, want 2", len(list.Commanders))
			}
			if got := len(list.Commanders) + len(list.Mainboard); got != game.OathbreakerDeckSize {
				t.Errorf("resolved to %d cards, want %d", got, game.OathbreakerDeckSize)
			}
		})
	}
}
