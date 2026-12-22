package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// search_next_turn_test.go pins Config.SearchNextTurnAnyEntry (#7184):
// next turn's unlock counts for a searched land that enters tapped.

func searchNextUntapped() *heuristic.Policy {
	off := heuristic.DefaultConfig()
	off.SearchNextTurnAnyEntry = false
	// #7184's NextTurnHandLand counts next turn's land drop, and the
	// Plains in hand casts Tyvar next turn with Command Tower and Temple
	// Garden, so the Forest's next-turn bonus needs it off too.
	off.NextTurnHandLand = false
	return heuristic.NewWithConfig(off)
}

// Audit game 62968b88, seat 3, turn 2 (atraxa-superfriends): Three
// Visits with Command Tower and Temple Garden tapped and Tyvar ({1}{B}{G})
// in hand. One more mana buys nothing this turn, so Overgrown Tomb
// enters tapped for free, casts Tyvar next turn as the Forest does, and
// makes black too. The Forest took the next-turn bonus alone.
func TestASearchTakesTheShocklandWhenTappedCostsNothing(t *testing.T) {
	seat := newSeat(0, withHand(
		spell(cardID(1), 0, "Tyvar, Jubilant Brawler", "{1}{B}{G}"),
		manaLand(cardID(2), 0, "Plains", "Basic Land — Plains", "{W}"),
	))
	cmdr := creature(cardID(999), 0, "Atraxa, Praetors' Voice", 4, 4, func(c *protocol.CardView) { c.ManaCost = "{G}{W}{U}{B}" })
	seat.Command = protocol.ZoneView{Kind: "command", Count: 1, Cards: []protocol.CardView{cmdr}}
	bf := []protocol.CardView{
		manaLand(cardID(20), 0, "Command Tower", "Land", "{W|U|B|R|G}"),
		manaLand(cardID(21), 0, "Temple Garden", "Land — Forest Plains", "{G|W}"),
	}
	for i := range bf {
		bf[i].Tapped = true
	}
	forest := manaLand(cardID(10), 0, "Forest", "Basic Land — Forest", "{G}")
	entering("untapped")(&forest)
	tomb := manaLand(cardID(11), 0, "Overgrown Tomb", "Land — Swamp Forest", "{B|G}")
	entering("pay_life")(&tomb)
	in := searchFor(t, seat, bf, forest, tomb)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "take Overgrown Tomb" {
		t.Errorf("chose %q, want the shockland that enters tapped for free", got)
	}
	if got := chose(t, in, decide(t, searchNextUntapped(), in)); got != "take Forest" {
		t.Errorf("SearchNextTurnAnyEntry off chose %q, want the Forest's next-turn bonus", got)
	}
}
