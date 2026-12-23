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

// TestLeftoverTreasureBuysARampCast pins #3615 data34's three boards:
// Arcane Signet, Perception Bobblehead and Rampant Growth castable in
// the bot's own main phase only by cracking a Treasure. Each cast makes
// a mana every turn, so it replaces the Treasure and is leftover again.
// With the switch off the bot keeps the Treasure and passes, as roll-up
// 38 did. TestLeftoverManaKeepsTheTreasures is the guard: the Dig Site's
// surveil makes no mana, so it still keeps the Treasures.
func TestLeftoverTreasureBuysARampCast(t *testing.T) {
	for _, tc := range []struct{ id, want string }{
		{"leftover-ramp-89b9cd28-1040-s2", "Cast Arcane Signet"},
		{"leftover-ramp-7a4a2dea-1391-s0", "Cast Perception Bobblehead"},
		{"leftover-ramp-8bbb50ce-757-s2", "Cast Rampant Growth"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			in := loadStrengthPosition(t, tc.id)
			chose := func(cfg Config) string {
				t.Helper()
				d, err := NewWithConfig(cfg).Decide(context.Background(), in)
				if err != nil {
					t.Fatal(err)
				}
				return in.Moves[d.Index].Label
			}
			if got := chose(DefaultConfig()); got != tc.want {
				t.Errorf("chose %q, want %q: the cast replaces the Treasure it cracks", got, tc.want)
			}
			off := DefaultConfig()
			off.LeftoverTreasureBuysMana = false
			if got := chose(off); got != "Pass priority" {
				t.Errorf("switch off: chose %q, want Pass priority (the Treasure kept)", got)
			}
		})
	}
}

// TestLeftoverRampSparesCreatures pins #7443's two boards (#3615
// data47): Thought Vessel castable only by sacrificing an Eldrazi Scion
// (otc 7470003 A, turn 7), and Conversion Apparatus only by sacrificing
// both Scions beside Drowner of Hope (m3c 7470024 A, turn 5). A Scion is
// a creature, not a Treasure, so the rock is not leftover and the bot
// passes. With the switch off it casts, as roll-up 45 did.
// TestLeftoverTreasureBuysARampCast is the guard: a Treasure still pays.
func TestLeftoverRampSparesCreatures(t *testing.T) {
	for _, tc := range []struct{ id, cast string }{
		{"leftover-scion-8e952896-1118-s1", "Cast Thought Vessel"},
		{"leftover-scion-6363a955-692-s2", "Cast Conversion Apparatus"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			in := loadStrengthPosition(t, tc.id)
			chose := func(cfg Config) string {
				t.Helper()
				d, err := NewWithConfig(cfg).Decide(context.Background(), in)
				if err != nil {
					t.Fatal(err)
				}
				return in.Moves[d.Index].Label
			}
			if got := chose(DefaultConfig()); got != "Pass priority" {
				t.Errorf("chose %q, want Pass priority: the cast sacrifices a Scion", got)
			}
			off := DefaultConfig()
			off.LeftoverRampSparesCreatures = false
			if got := chose(off); got != tc.cast {
				t.Errorf("switch off: chose %q, want %q (the Scion spent)", got, tc.cast)
			}
		})
	}
}
