package botarena_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/botarena"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// TestCyclingBattleDeck: #8753's arena deck holds four each of its four
// cycling cards, by the keys the catalog registers them under.
func TestCyclingBattleDeck(t *testing.T) {
	deck := botarena.CyclingBattleDeck([16]byte{})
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
		cycling := false
		for _, a := range s.Activated {
			cycling = cycling || a.Cycling
		}
		if !cycling {
			t.Errorf("%s has no cycling for the arena to measure", c.Name)
		}
	}
	for _, name := range []string{"Webstrike Elite", "Decree of Justice", "Deem Worthy", "Solar Blast"} {
		if n[name] != 4 {
			t.Errorf("%d %s, want 4", n[name], name)
		}
	}
	if !botarena.IsSynthetic(botarena.CyclingDeckID) {
		t.Error("cycling-battle needs no Scryfall dump")
	}
}
