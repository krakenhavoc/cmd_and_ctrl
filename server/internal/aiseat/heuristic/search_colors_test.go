package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// search_colors_test.go pins Config.SearchColorsAhead (#7184): a land
// search counts a commander on the battlefield's colours and the lands
// already in hand.

func searchColorsNow() *heuristic.Policy {
	off := heuristic.DefaultConfig()
	off.SearchColorsAhead = false
	return heuristic.NewWithConfig(off)
}

func windgraceOut() protocol.CardView {
	return creature(cardID(999), 0, "Lord Windgrace", 5, 7, func(c *protocol.CardView) {
		c.ManaCost = "{2}{B}{R}{G}"
		c.IsCommander = true
	})
}

func basics() []protocol.CardView {
	sw := manaLand(cardID(10), 0, "Swamp", "Basic Land — Swamp", "{B}")
	fo := manaLand(cardID(11), 0, "Forest", "Basic Land — Forest", "{G}")
	mo := manaLand(cardID(12), 0, "Mountain", "Basic Land — Mountain", "{R}")
	return []protocol.CardView{sw, fo, mo}
}

// judged-4f508dcf-739-s2: Rampant Growth with Lord Windgrace out, black
// from Woodland Cemetery and Overgrown Tomb, red only from Cinder Glade,
// and Assassin's Trophy's {B} in hand. The Swamp was a third black
// source; the deck's red was one land deep.
func TestALandSearchCountsTheCommanderOnTheBattlefield(t *testing.T) {
	seat := newSeat(0, withHand(
		spell(cardID(1), 0, "Life from the Loam", "{1}{G}"),
		spell(cardID(2), 0, "Assassin's Trophy", "{B}{G}"),
	))
	bf := []protocol.CardView{
		windgraceOut(),
		manaLand(cardID(20), 0, "Forest", "Basic Land — Forest", "{G}"),
		manaLand(cardID(21), 0, "Cinder Glade", "Land — Mountain Forest", "{R|G}"),
		manaLand(cardID(22), 0, "Woodland Cemetery", "Land", "{B|G}"),
		manaLand(cardID(23), 0, "Overgrown Tomb", "Land — Swamp Forest", "{B|G}"),
	}
	in := searchFor(t, seat, bf, basics()...)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "take Mountain" {
		t.Errorf("chose %q, want the Mountain the commander's red lacks", got)
	}
	if got := chose(t, in, decide(t, searchColorsNow(), in)); got != "take Swamp" {
		t.Errorf("SearchColorsAhead off chose %q, want the Swamp the hand's Trophy asks for", got)
	}
}

// judged-54c718ea-736-s0: the hand already holds Forest, Forest, Swamp
// and Dragonskull Summit, so black and green are coming; red is not.
func TestALandSearchCountsTheLandsInHand(t *testing.T) {
	seat := newSeat(0, withHand(
		spell(cardID(1), 0, "Life from the Loam", "{1}{G}"),
		manaLand(cardID(2), 0, "Dragonskull Summit", "Land", "{B|R}"),
		manaLand(cardID(3), 0, "Forest", "Basic Land — Forest", "{G}"),
		manaLand(cardID(4), 0, "Forest", "Basic Land — Forest", "{G}"),
		manaLand(cardID(5), 0, "Swamp", "Basic Land — Swamp", "{B}"),
	))
	bf := []protocol.CardView{
		windgraceOut(),
		manaLand(cardID(20), 0, "Forest", "Basic Land — Forest", "{G}"),
		manaLand(cardID(21), 0, "Cinder Glade", "Land — Mountain Forest", "{R|G}"),
		manaLand(cardID(22), 0, "Woodland Cemetery", "Land", "{B|G}"),
	}
	in := searchFor(t, seat, bf, basics()...)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "take Mountain" {
		t.Errorf("chose %q, want the Mountain no land in hand makes", got)
	}
}

// Without a commander on the battlefield and no lands in hand, the
// reading is landColorFit's: the hand's need decides.
func TestALandSearchStillTakesTheHandsColour(t *testing.T) {
	seat := newSeat(0, withHand(spell(cardID(1), 0, "Counterspell", "{U}{U}")))
	bf := []protocol.CardView{manaLand(cardID(20), 0, "Mountain", "Basic Land — Mountain", "{R}")}
	is := manaLand(cardID(10), 0, "Island", "Basic Land — Island", "{U}")
	mo := manaLand(cardID(11), 0, "Mountain", "Basic Land — Mountain", "{R}")
	in := searchFor(t, seat, bf, mo, is)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "take Island" {
		t.Errorf("chose %q, want the Island Counterspell asks for", got)
	}
}
