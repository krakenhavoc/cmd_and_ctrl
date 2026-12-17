package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// checkland_test.go is #6775: a checkland's "enters tapped unless you
// control an Island or a Swamp" (land_entry_unless_land_types).

func checkland(id string) protocol.CardView {
	c := namedLand(id, "Drowned Catacomb", "Land", tapsFor("{U|B}"))
	c.Purpose = &protocol.PurposeView{LandEntryUnlessLandTypes: "Island Swamp"}
	return c
}

// Round 11's seed 15013 (esper-control, its turn 4): Path of Ancestry,
// Mana Confluence and Shipwreck Marsh in play, an Island and Drowned
// Catacomb in hand. The Catacomb entered tapped, and Y'shtola waited a
// turn.
func TestChecklandWithoutItsTypesIsATapland(t *testing.T) {
	lands := []protocol.CardView{
		checkland(cardID(1)),
		untappedLand(cardID(2), "Island", "Basic Land — Island", "{U}"),
	}
	spells := []protocol.CardView{creature(cardID(3), 0, "Four-drop", 4, 4, withCost("{1}{W}{U}{B}"))}
	bf := []protocol.CardView{
		untappedLand(cardID(10), "Path of Ancestry", "Land", "{W|U|B|R|G}"),
		untappedLand(cardID(11), "Mana Confluence", "Land", "{W|U|B|R|G}"),
		untappedLand(cardID(12), "Shipwreck Marsh", "Land", "{U|B}"),
	}
	if got := chooseLand(t, heuristic.New(), lands, spells, bf); got != "Island" {
		t.Fatalf("played %s, which enters tapped with no Island or Swamp, over the Island that casts the 4-drop", got)
	}
	cfg := heuristic.DefaultConfig()
	cfg.CheckLandEntry = false
	if got := chooseLand(t, heuristic.NewWithConfig(cfg), lands, spells, bf); got != "Drowned Catacomb" {
		t.Fatalf("with CheckLandEntry off played %s; the test no longer shows the difference", got)
	}
}

// With an Island in play the checkland enters untapped and its second
// colour wins the tie.
func TestChecklandWithItsTypeIsUntapped(t *testing.T) {
	lands := []protocol.CardView{
		untappedLand(cardID(2), "Island", "Basic Land — Island", "{U}"),
		checkland(cardID(1)),
	}
	spells := []protocol.CardView{creature(cardID(3), 0, "Three-drop", 3, 3, withCost("{1}{U}{B}"))}
	bf := []protocol.CardView{
		untappedLand(cardID(10), "Island", "Basic Land — Island", "{U}"),
		untappedLand(cardID(11), "Plains", "Basic Land — Plains", "{W}"),
	}
	if got := chooseLand(t, heuristic.New(), lands, spells, bf); got != "Drowned Catacomb" {
		t.Fatalf("played %s; the Catacomb enters untapped beside an Island and makes the black", got)
	}
}

func slowland(id string) protocol.CardView {
	c := namedLand(id, "Deserted Beach", "Land", tapsFor("{W|U}"))
	c.Purpose = &protocol.PurposeView{LandEntryOtherLandsAtLeast: 2}
	return c
}

// Round 11's seed 15040 (esper-control, turn 1): Deserted Beach, Island
// and Underground River in hand with Sol Ring. The Beach entered tapped
// and Sol Ring waited a turn.
func TestSlowlandOnTurnOneIsATapland(t *testing.T) {
	sol := artifact(cardID(4), 0, "Sol Ring")
	sol.ManaCost = "{1}"
	sol.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{C}{C}"}}
	lands := []protocol.CardView{
		slowland(cardID(1)),
		untappedLand(cardID(2), "Island", "Basic Land — Island", "{U}"),
	}
	if got := chooseLand(t, heuristic.New(), lands, []protocol.CardView{sol}, nil); got != "Island" {
		t.Fatalf("played %s, which enters tapped with no other lands, over the Island that casts Sol Ring", got)
	}
	cfg := heuristic.DefaultConfig()
	cfg.CheckLandEntry = false
	if got := chooseLand(t, heuristic.NewWithConfig(cfg), lands, []protocol.CardView{sol}, nil); got != "Deserted Beach" {
		t.Fatalf("with CheckLandEntry off played %s; the test no longer shows the difference", got)
	}
	// With two other lands it enters untapped, and its second colour wins.
	bf := []protocol.CardView{
		untappedLand(cardID(10), "Island", "Basic Land — Island", "{U}"),
		untappedLand(cardID(11), "Swamp", "Basic Land — Swamp", "{B}"),
	}
	two := creature(cardID(3), 0, "Three-drop", 3, 3, withCost("{1}{W}{U}"))
	if got := chooseLand(t, heuristic.New(), lands, []protocol.CardView{two}, bf); got != "Deserted Beach" {
		t.Fatalf("played %s; the Beach enters untapped beside two lands and makes the white", got)
	}
}
