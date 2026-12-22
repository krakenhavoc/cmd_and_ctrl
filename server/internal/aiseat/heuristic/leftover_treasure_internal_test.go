package heuristic

import (
	"context"
	"strings"
	"testing"
)

// TestLeftoverManaKeepsTheTreasures pins #3615 judged24's
// judged-8537368e-2470-s1: the end step before the bot's turn, every
// land but Tocasia's Dig Site tapped, four Treasures untapped. The Dig
// Site's {3}, {T}: surveil 1 would crack three of them, so it is not
// leftover mana and the bot passes. With the switch off it surveils.
// With the lands untapped the same activation is leftover again.
func TestLeftoverManaKeepsTheTreasures(t *testing.T) {
	in := loadStrengthPosition(t, "judged-8537368e-2470-s1")
	chose := func(cfg Config) string {
		t.Helper()
		d, err := NewWithConfig(cfg).Decide(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		return in.Moves[d.Index].Label
	}
	if got := chose(DefaultConfig()); got != "Pass priority" {
		t.Errorf("chose %q, want Pass priority: the surveil cracks three Treasures", got)
	}
	off := DefaultConfig()
	off.LeftoverKeepsTreasures = false
	if got := chose(off); !strings.HasPrefix(got, "Tocasia's Dig Site") {
		t.Errorf("switch off: chose %q, want the old Dig Site activation", got)
	}
	// The guard: with its lands untapped the mana empties unused, so the
	// surveil is leftover again.
	cards := in.View.Battlefield.Cards
	for i := range cards {
		if cards[i].Controller == in.Seat.String() && isLand(&cards[i]) {
			cards[i].Tapped = false
		}
	}
	if got := chose(DefaultConfig()); !strings.HasPrefix(got, "Tocasia's Dig Site") {
		t.Errorf("lands untapped: chose %q, want the Dig Site's leftover surveil", got)
	}
}
