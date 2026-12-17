package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// fastland_test.go is #6654's fastland: "enters tapped unless you
// control two or fewer other lands" (land_entry_other_lands_at_most 2).

func fastland(id string) protocol.CardView {
	c := namedLand(id, "Spirebluff Canal", "Land", tapsFor("{U|R}"))
	c.Purpose = &protocol.PurposeView{LandEntryOtherLandsAtMost: 2}
	return c
}

func untappedLand(id, name, typeLine, produced string) protocol.CardView {
	c := namedLand(id, name, typeLine, tapsFor(produced))
	c.Purpose = &protocol.PurposeView{LandEntry: "untapped"}
	return c
}

// While it still enters untapped, the fastland goes before a land that
// is untapped whenever it is played (judged-2485a7fe-231-s0).
func TestFastlandIsPlayedWhileItEntersUntapped(t *testing.T) {
	lands := []protocol.CardView{
		untappedLand(cardID(1), "Command Tower", "Land", "{U|R}"),
		fastland(cardID(2)),
	}
	spells := []protocol.CardView{creature(cardID(3), 0, "Young Pyromancer", 2, 1, withCost("{1}{R}"))}
	bf := []protocol.CardView{untappedLand(cardID(5), "Island", "Basic Land — Island", "{U}")}
	if got := chooseLand(t, heuristic.New(), lands, spells, bf); got != "Spirebluff Canal" {
		t.Fatalf("played %s with the fastland still untapped", got)
	}
	if got := chooseLand(t, noLandColours(), lands, spells, bf); got == "Spirebluff Canal" {
		t.Fatalf("with LandDropColours off played the fastland; the test no longer shows the difference")
	}
}

// With three other lands the fastland enters tapped, and a tapped land is
// not the drop when the untapped one casts a spell this turn.
func TestFastlandIsATaplandLate(t *testing.T) {
	lands := []protocol.CardView{
		fastland(cardID(2)),
		untappedLand(cardID(1), "Mountain", "Basic Land — Mountain", "{R}"),
	}
	spells := []protocol.CardView{creature(cardID(3), 0, "Ravager", 4, 4, withCost("{3}{R}"))}
	var bf []protocol.CardView
	for i := range 3 {
		bf = append(bf, untappedLand(cardID(10+i), "Island", "Basic Land — Island", "{U}"))
	}
	if got := chooseLand(t, heuristic.New(), lands, spells, bf); got != "Mountain" {
		t.Fatalf("played %s, which enters tapped, over the Mountain that casts the 4-drop", got)
	}
}
