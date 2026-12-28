package botarena_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/botarena"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// TestTapsBattleDeck: #9479's arena deck holds four each of its four tap
// spells, by the keys the catalog registers them under, and each declares its
// tap.
func TestTapsBattleDeck(t *testing.T) {
	deck := botarena.TapsBattleDeck([16]byte{})
	if want := len(botarena.BattleDeck([16]byte{})); len(deck) != want {
		t.Errorf("%d cards, want BattleDeck's %d", len(deck), want)
	}
	n := map[string]int{}
	for _, c := range deck {
		n[c.Name]++
		if c.OracleID == "" {
			continue
		}
		s, ok := effects.Lookup(c.OracleID)
		if !ok || s.Name != c.Name {
			t.Fatalf("%s is dealt by %s, which the catalog does not register under that name", c.Name, c.OracleID)
		}
		if list := s.Purpose.Targets.List(); len(list) == 0 || list[0].Taps == "" {
			t.Errorf("%s declares no tap for the arena to measure", c.Name)
		}
	}
	for _, name := range []string{"Pressure Point", "Repel the Darkness", "Hithlain Knots", "Downpour"} {
		if n[name] != 4 {
			t.Errorf("%d %s, want 4", n[name], name)
		}
	}
	if !botarena.IsSynthetic(botarena.TapsDeckID) {
		t.Error("taps-battle needs no Scryfall dump")
	}
}
