package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestAWalkerCastCountsItsSacrificeRemoval pins Config.PriceLandingSacrifice
// (#7652): Grist, the Hunger Tide's −2 on landing.
func TestAWalkerCastCountsItsSacrificeRemoval(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	off := cfg
	off.PriceLandingSacrifice = false
	grist := func(label string) protocol.CardView {
		return protocol.CardView{InstanceID: cardID(1), Name: "Grist, the Hunger Tide",
			Owner: seatID(0).String(), Controller: seatID(0).String(),
			TypeLine: "Legendary Planeswalker Creature — Grist Insect", ManaCost: "{1}{B}{G}", KnownByYou: true, StartingLoyalty: 3,
			AbilityRows: []protocol.AbilityRowView{{Kind: "activated", Label: label + ": You may sacrifice a creature. When you do, destroy target creature or planeswalker.",
				Purpose: &protocol.PurposeView{SacrificePayoff: &protocol.SacrificePayoffView{DestroysCreatureOrPlaneswalker: true}}}}}
	}
	dragon := creature(cardID(20), 1, "Korvold", 10, 10)
	fodder := creature(cardID(21), 0, "Squirrel", 1, 1)
	for _, tc := range []struct {
		name string
		c    protocol.CardView
		bf   []protocol.CardView
		want bool
	}{
		{"a dragon and fodder", grist("−2"), []protocol.CardView{dragon, fodder}, true},
		{"no creature to give up", grist("−2"), []protocol.CardView{dragon}, false},
		{"nothing to destroy", grist("−2"), []protocol.CardView{fodder}, false},
		{"more loyalty than it lands with", grist("−4"), []protocol.CardView{dragon, fodder}, false},
	} {
		with, _ := castRank(t, cfg, tc.c, tc.bf...)
		without, _ := castRank(t, off, tc.c, tc.bf...)
		if got := with - without; (got > 0) != tc.want || got < 0 {
			t.Errorf("%s adds %.2f to the cast, want more than nothing: %v", tc.name, got, tc.want)
		}
	}
}
