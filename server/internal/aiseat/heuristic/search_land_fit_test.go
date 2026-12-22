package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// search_land_fit_test.go pins Config.SearchLandFit (#7184): a searched
// shockland pays for the life it asks, and a searched basic counts what
// it lets the bot cast next turn, commander included.

func searchLandFitOff() *heuristic.Policy {
	off := heuristic.DefaultConfig()
	off.SearchLandFit = false
	off.SearchFillsShortColor = false // #7343 reads the commander's short colour on its own
	return heuristic.NewWithConfig(off)
}

// judged-6946637d-1115-s3: a fetch took Watery Grave over Underground
// Sea. Both make {U} or {B}; the Grave asks for 2 life or enters tapped.
// Here the bot's untapped Mountain and one more mana would cast
// Counterspell, which neither dual makes castable alone.
func TestAFetchTakesTheTrueDualOverTheShockland(t *testing.T) {
	hand := withHand(spell(cardID(1), 0, "Counterspell", "{U}{U}"))
	bf := []protocol.CardView{manaLand(cardID(20), 0, "Mountain", "Basic Land — Mountain", "{R}")}
	grave := manaLand(cardID(10), 0, "Watery Grave", "Land — Island Swamp", "{U|B}")
	entering("pay_life")(&grave)
	sea := manaLand(cardID(11), 0, "Underground Sea", "Land — Island Swamp", "{U|B}")
	entering("untapped")(&sea)
	in := searchFor(t, newSeat(0, hand), bf, grave, sea)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "take Underground Sea" {
		t.Errorf("chose %q, want the dual that asks for no life", got)
	}
	if got := chose(t, in, decide(t, searchLandFitOff(), in)); got != "take Watery Grave" {
		t.Errorf("SearchLandFit off chose %q, want the first of the two equal duals", got)
	}
}

// With nothing for the untapped mana to buy this turn the shockland
// enters tapped for free, so it still beats a basic of one of its
// colours when the hand needs both.
func TestAFetchStillTakesAShocklandOverABasic(t *testing.T) {
	hand := withHand(spell(cardID(1), 0, "Seven-Drop", "{5}{U}{B}"))
	grave := manaLand(cardID(10), 0, "Watery Grave", "Land — Island Swamp", "{U|B}")
	entering("pay_life")(&grave)
	swamp := manaLand(cardID(11), 0, "Swamp", "Basic Land — Swamp", "{B}")
	entering("untapped")(&swamp)
	in := searchFor(t, newSeat(0, hand), nil, swamp, grave)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "take Watery Grave" {
		t.Errorf("chose %q, want the shockland that makes both colours", got)
	}
}

// judged-ab85b87b-617-s0: an opponent's Path to Exile offered the bot a
// basic with its lands tapped. Hallowed Fountain already gives the blue
// for An Offer You Can't Refuse; only a Forest casts Kynaios and Tiro
// next turn. The Island "unlocked" the one-drop on this turn's tapped
// lands and was taken.
func TestABasicSearchTakesTheColourTheCommanderLacks(t *testing.T) {
	seat := newSeat(0, withHand(
		spell(cardID(1), 0, "An Offer You Can't Refuse", "{U}"),
		spell(cardID(2), 0, "Arcane Denial", "{1}{U}"),
	))
	cmdr := creature(cardID(999), 0, "Kynaios and Tiro of Meletis", 2, 8, func(c *protocol.CardView) { c.ManaCost = "{R}{G}{W}{U}" })
	seat.Command = protocol.ZoneView{Kind: "command", Count: 1, Cards: []protocol.CardView{cmdr}}
	bf := []protocol.CardView{
		manaLand(cardID(20), 0, "Hallowed Fountain", "Land — Plains Island", "{W|U}"),
		manaLand(cardID(21), 0, "Mountain", "Basic Land — Mountain", "{R}"),
		manaLand(cardID(22), 0, "Plains", "Basic Land — Plains", "{W}"),
		manaLand(cardID(23), 0, "Plains", "Basic Land — Plains", "{W}"),
	}
	for i := range bf {
		bf[i].Tapped = true
	}
	island := manaLand(cardID(10), 0, "Island", "Basic Land — Island", "{U}")
	entering("untapped")(&island)
	forest := manaLand(cardID(11), 0, "Forest", "Basic Land — Forest", "{G}")
	entering("untapped")(&forest)
	in := searchFor(t, seat, bf, island, forest)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "take Forest" {
		t.Errorf("chose %q, want the Forest that casts the commander next turn", got)
	}
	if got := chose(t, in, decide(t, searchLandFitOff(), in)); got != "take Island" {
		t.Errorf("SearchLandFit off chose %q, want the Island this turn's tapped lands lack", got)
	}
}
