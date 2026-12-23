package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// search_landfall_test.go pins Config.SearchLaterLandfall (#7224): a
// searched fetch land is worth the landfall its crack will set off, and a
// bounce land the landfall of the land it returns.

func searchLandfallBlind() *heuristic.Policy {
	off := heuristic.DefaultConfig()
	off.SearchLaterLandfall = false
	return heuristic.NewWithConfig(off)
}

func searchedFetch(id, name string, lands, life int) protocol.CardView {
	c := land(id, 0)
	c.Name, c.TypeLine, c.ManaAbilities = name, "Land", nil
	c.Purpose = &protocol.PurposeView{LandEntry: "untapped", FetchesLands: lands, FetchLife: life}
	return c
}

// judged21, seed 175209, at a readable size: with Tatyova out the fetch
// is a second card and life later; with nothing out the dual is better.
func TestASearchCountsAFetchsLaterLandfall(t *testing.T) {
	dual := manaLand(cardID(10), 0, "Tropical Island", "Land — Forest Island", "{G|U}")
	entering("untapped")(&dual)
	vista := searchedFetch(cardID(11), "Prismatic Vista", 1, 1)
	forest := func() []protocol.CardView {
		return []protocol.CardView{
			manaLand(cardID(20), 0, "Forest", "Basic Land — Forest", "{G}"),
			manaLand(cardID(21), 0, "Island", "Basic Land — Island", "{U}"),
		}
	}
	out := searchFor(t, newSeat(0), append(forest(), tatyova(cardID(30), 0)), dual, vista)
	if got := chose(t, out, decide(t, heuristic.New(), out)); got != "take Prismatic Vista" {
		t.Errorf("Tatyova out: chose %q, want the fetch", got)
	}
	if got := chose(t, out, decide(t, searchLandfallBlind(), out)); got != "take Tropical Island" {
		t.Errorf("switch off: chose %q; the test no longer shows the difference", got)
	}
	none := searchFor(t, newSeat(0), forest(), dual, vista)
	if got := chose(t, none, decide(t, heuristic.New(), none)); got != "take Tropical Island" {
		t.Errorf("no payoff out: chose %q, want the dual", got)
	}
	theirs := searchFor(t, newSeat(0), append(forest(), tatyova(cardID(30), 1)), dual, vista)
	if got := chose(t, theirs, decide(t, heuristic.New(), theirs)); got != "take Tropical Island" {
		t.Errorf("an opponent's Tatyova: chose %q, want the dual", got)
	}
}

// judged19's f5a4e379: Simic Growth Chamber returns a land for the turn's
// unused drop, a landfall now, so it stays ahead of a fetch's later one.
func TestASearchCountsTheBouncedLandsLandfall(t *testing.T) {
	chamber := manaLand(cardID(10), 0, "Simic Growth Chamber", "Land", "{G}{U}")
	chamber.Purpose = &protocol.PurposeView{LandEntry: "tapped", ReturnsLandOnEntry: true}
	passage := searchedFetch(cardID(11), "Fabled Passage", 1, 0)
	seat := newSeat(0)
	seat.LandDropsPerTurn = 1
	bf := []protocol.CardView{
		manaLand(cardID(20), 0, "Forest", "Basic Land — Forest", "{G}"),
		manaLand(cardID(21), 0, "Island", "Basic Land — Island", "{U}"),
		tatyova(cardID(30), 0), tatyova(cardID(31), 0),
	}
	in := searchFor(t, seat, bf, passage, chamber)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "take Simic Growth Chamber" {
		t.Errorf("chose %q, want the bounce land: its landfall is this turn", got)
	}
}
