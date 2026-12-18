package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// battle_land_test.go is #6765: a battle land's "enters tapped unless
// you control two or more basic lands" (land_entry_basics_at_least).

func battleLand(id string) protocol.CardView {
	c := namedLand(id, "Prairie Stream", "Land — Plains Island", tapsFor("{W|U}"))
	c.Purpose = &protocol.PurposeView{LandEntryBasicsAtLeast: 2}
	return c
}

// Round 11's judged-d5b862da-874-s0 (blc-family-matters, seed 24507,
// round 5): Clifftop Retreat, Command Tower, Glacial Fortress and one
// Mountain in play; Prairie Stream, an Island and a Mountain in hand
// with Arthur, Marigold Knight at five. Prairie Stream entered tapped
// beside one basic and Arthur waited a turn.
func TestBattleLandWithOneBasicIsATapland(t *testing.T) {
	lands := []protocol.CardView{
		battleLand(cardID(1)),
		untappedLand(cardID(2), "Island", "Basic Land — Island", "{U}"),
		untappedLand(cardID(3), "Mountain", "Basic Land — Mountain", "{R}"),
	}
	spells := []protocol.CardView{creature(cardID(4), 0, "Five-drop", 4, 4, withCost("{2}{U}{R}{W}"))}
	bf := []protocol.CardView{
		untappedLand(cardID(10), "Clifftop Retreat", "Land", "{R|W}"),
		untappedLand(cardID(11), "Command Tower", "Land", "{W|U|R}"),
		untappedLand(cardID(12), "Mountain", "Basic Land — Mountain", "{R}"),
		untappedLand(cardID(13), "Glacial Fortress", "Land", "{W|U}"),
	}
	got := chooseLand(t, heuristic.New(), lands, spells, bf)
	if got != "Island" && got != "Mountain" {
		t.Fatalf("played %s, which enters tapped beside one basic, over a basic that casts the five-drop", got)
	}
	cfg := heuristic.DefaultConfig()
	cfg.BattleLandEntry = false
	if got := chooseLand(t, heuristic.NewWithConfig(cfg), lands, spells, bf); got != "Prairie Stream" {
		t.Fatalf("with BattleLandEntry off played %s; the test no longer shows the difference", got)
	}
}

// With two basics in play it enters untapped, and its second colour
// wins the tie.
func TestBattleLandWithTwoBasicsIsUntapped(t *testing.T) {
	lands := []protocol.CardView{
		untappedLand(cardID(2), "Mountain", "Basic Land — Mountain", "{R}"),
		battleLand(cardID(1)),
	}
	spells := []protocol.CardView{creature(cardID(4), 0, "Three-drop", 3, 3, withCost("{1}{W}{U}"))}
	bf := []protocol.CardView{
		untappedLand(cardID(10), "Mountain", "Basic Land — Mountain", "{R}"),
		untappedLand(cardID(11), "Plains", "Basic Land — Plains", "{W}"),
	}
	if got := chooseLand(t, heuristic.New(), lands, spells, bf); got != "Prairie Stream" {
		t.Fatalf("played %s; Prairie Stream enters untapped beside two basics and makes the blue", got)
	}
}
