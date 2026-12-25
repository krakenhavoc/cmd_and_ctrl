package botarena_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/botarena"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TestCountersBattleDeck: #8250's arena deck holds eight Gifts of the
// Viper, by the key of a card that declares its counters.
func TestCountersBattleDeck(t *testing.T) {
	deck := botarena.CountersBattleDeck([16]byte{})
	if want := len(botarena.BattleDeck([16]byte{})); len(deck) != want {
		t.Errorf("%d cards, want BattleDeck's %d", len(deck), want)
	}
	gifts := 0
	for _, c := range deck {
		if c.Name != "Gift of the Viper" {
			continue
		}
		gifts++
		s, ok := effects.Lookup(c.OracleID)
		if !ok || s.Name != c.Name {
			t.Fatalf("Gift of the Viper is dealt by %s, which the catalog does not register under that name", c.OracleID)
		}
		if ts := s.Purpose.Targets.List(); len(ts) != 1 || ts[0].Lasting != game.TargetBenefit || ts[0].Pump == nil {
			t.Error("Gift of the Viper declares no counters for the arena to measure")
		}
	}
	if gifts != 8 {
		t.Errorf("%d Gifts of the Viper, want 8", gifts)
	}
	if !botarena.IsSynthetic(botarena.CountersDeckID) {
		t.Error("counters-battle needs no Scryfall dump")
	}
}
