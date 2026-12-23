package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// search_entry_board_test.go pins Config.SearchEntryByBoard (#7266): a
// searched land's entry is read off the board.

func searchEntryRaw() *heuristic.Policy {
	off := heuristic.DefaultConfig()
	off.SearchEntryByBoard = false
	return heuristic.NewWithConfig(off)
}

// canopyVista is a battle land: it enters tapped unless its controller
// has two or more basic lands.
func canopyVista(id string) protocol.CardView {
	c := manaLand(id, 0, "Canopy Vista", "Land — Forest Plains", "{G|W}")
	c.Purpose = &protocol.PurposeView{LandEntryBasicsAtLeast: 2}
	return c
}

// 56209 A, turn 2: Three Visits with Drowned Catacomb and Overgrown Tomb
// tapped for it and no basic out. Canopy Vista would enter tapped; the
// raw read saw an empty land_entry and took it over Temple Garden.
func TestASearchChargesABattleLandWithNoBasicsOut(t *testing.T) {
	seat := newSeat(0, withHand(spell(cardID(1), 0, "Kiora, Behemoth Beckoner", "{2}{G}{U}")))
	bf := []protocol.CardView{
		manaLand(cardID(20), 0, "Drowned Catacomb", "Land", "{U|B}"),
		manaLand(cardID(21), 0, "Overgrown Tomb", "Land — Swamp Forest", "{B|G}"),
	}
	for i := range bf {
		bf[i].Tapped = true
	}
	vista := canopyVista(cardID(10))
	garden := manaLand(cardID(11), 0, "Temple Garden", "Land — Forest Plains", "{G|W}")
	entering("pay_life")(&garden)
	in := searchFor(t, seat, bf, vista, garden)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "take Temple Garden" {
		t.Errorf("chose %q, want the shockland: the battle land enters tapped with no basic out", got)
	}
	if got := chose(t, in, decide(t, searchEntryRaw(), in)); got != "take Canopy Vista" {
		t.Errorf("SearchEntryByBoard off chose %q, want the battle land read as untapped", got)
	}
}

// With two basics out the battle land enters untapped for free, and it
// still beats the shockland.
func TestASearchStillTakesABattleLandWithTwoBasicsOut(t *testing.T) {
	seat := newSeat(0, withHand(spell(cardID(1), 0, "Kiora, Behemoth Beckoner", "{2}{G}{U}")))
	bf := []protocol.CardView{
		manaLand(cardID(20), 0, "Forest", "Basic Land — Forest", "{G}"),
		manaLand(cardID(21), 0, "Plains", "Basic Land — Plains", "{W}"),
	}
	for i := range bf {
		bf[i].Tapped = true
	}
	garden := manaLand(cardID(11), 0, "Temple Garden", "Land — Forest Plains", "{G|W}")
	entering("pay_life")(&garden)
	in := searchFor(t, seat, bf, garden, canopyVista(cardID(10)))
	for name, p := range map[string]*heuristic.Policy{"on": heuristic.New(), "off": searchEntryRaw()} {
		if got := chose(t, in, decide(t, p, in)); got != "take Canopy Vista" {
			t.Errorf("SearchEntryByBoard %s chose %q, want the battle land that enters untapped", name, got)
		}
	}
}
