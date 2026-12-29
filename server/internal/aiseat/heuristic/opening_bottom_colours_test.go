package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// opening_bottom_colours_test.go is Config.OpeningBottomKeepsColours
// (#9506): a London keep that holds the lands it wants still reads its
// spells' coloured pips, so the land it bottoms is one of the colour it
// has enough of. Both hands are from the arena's two-colour Standard
// deck (arena-standard-boros), 1v1, one mulligan.

func bottomColours(t *testing.T, on bool, hand []protocol.CardView) string {
	t.Helper()
	cfg := heuristic.DefaultConfig()
	cfg.OpeningBottomKeepsColours = on
	// bot312's dual tie-break is the next step; off here, so "off"
	// is the window as it was.
	cfg.OpeningBottomKeepsDuals = false
	in := bottomInputSeat(t, hand, false)
	return chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
}

// Seed 2681013, seat 1: Plains, three Mountains, Inspiring Vantage,
// Dauntless Veteran and Knight of Grace. It bottomed the Plains, so the
// Veteran's {W}{W} had one source.
func borosWhiteSpellsRedLands() []protocol.CardView {
	return []protocol.CardView{
		basic(cardID(1), "Plains", "{W}"),
		basic(cardID(2), "Mountain", "{R}"),
		basic(cardID(3), "Mountain", "{R}"),
		basic(cardID(4), "Mountain", "{R}"),
		typed(cardID(5), "Dauntless Veteran", "{1}{W}{W}", "Creature — Human Soldier", 2, 2),
		typed(cardID(6), "Knight of Grace", "{1}{W}", "Creature — Human Knight", 2, 2),
		dual(cardID(7), "Inspiring Vantage", "{R|W}"),
	}
}

// Seed 2680008, seat 1: Lightning Helix, Inspiring Vantage, Plains,
// Mountain, Plains, Emberheart Challenger and Sunspine Lynx. It
// bottomed the Vantage, so the Lynx's {R}{R} had one source.
func borosRedSpellsDualFirst() []protocol.CardView {
	return []protocol.CardView{
		sorcery(cardID(1), 0, "Lightning Helix", "{R}{W}", nil),
		dual(cardID(2), "Inspiring Vantage", "{R|W}"),
		basic(cardID(3), "Plains", "{W}"),
		basic(cardID(4), "Mountain", "{R}"),
		basic(cardID(5), "Plains", "{W}"),
		typed(cardID(6), "Emberheart Challenger", "{1}{R}", "Creature — Mouse Warrior", 2, 2),
		typed(cardID(7), "Sunspine Lynx", "{2}{R}{R}", "Creature — Elemental Cat", 5, 4),
	}
}

func TestOpeningBottomKeepsTheColourItIsShortOf(t *testing.T) {
	if got := bottomColours(t, true, borosWhiteSpellsRedLands()); got != "bottom Mountain" {
		t.Errorf("white spells: chose %q, want a Mountain on the bottom", got)
	}
	if got := bottomColours(t, false, borosWhiteSpellsRedLands()); got != "bottom Plains" {
		t.Errorf("white spells, off: chose %q, want the Plains (the window as it was)", got)
	}
	if got := bottomColours(t, true, borosRedSpellsDualFirst()); got != "bottom Plains" {
		t.Errorf("red spells: chose %q, want a Plains on the bottom", got)
	}
	if got := bottomColours(t, false, borosRedSpellsDualFirst()); got != "bottom Inspiring Vantage" {
		t.Errorf("red spells, off: chose %q, want the Vantage (the window as it was)", got)
	}
}

// A keep short of lands is untouched: the old shortfall discount still
// prices it, and a mono-coloured keep has no colour to be short of.
func TestOpeningBottomKeepsColoursLeavesMonoKeeps(t *testing.T) {
	for _, on := range []bool{true, false} {
		if got := bottomColours(t, on, goblinRushFourLands()); got != "bottom Mountain" {
			t.Errorf("on=%v: chose %q, want a Mountain on the bottom", on, got)
		}
	}
}

func TestOpeningBottomKeepsColoursIsOffInBaselineConfig(t *testing.T) {
	if heuristic.BaselineConfig().OpeningBottomKeepsColours || !heuristic.DefaultConfig().OpeningBottomKeepsColours {
		t.Error("OpeningBottomKeepsColours: want on in DefaultConfig and off in BaselineConfig")
	}
}
