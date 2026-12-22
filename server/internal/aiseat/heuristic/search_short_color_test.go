package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// search_short_color_test.go pins Config.SearchFillsShortColor (#7343):
// a land search fills the colour a card is short of, by its best colour
// rather than the count of its colours, and takes the land subtype a
// landfall payoff on the board pays for.

func searchColorSum() *heuristic.Policy {
	off := heuristic.DefaultConfig()
	off.SearchFillsShortColor = false
	return heuristic.NewWithConfig(off)
}

func withEntry(c protocol.CardView, entry string) protocol.CardView {
	c.Purpose = &protocol.PurposeView{LandEntry: entry}
	return c
}

// judged-f89d3a49-881-s1 (seed 860506, atraxa-superfriends, turn 20):
// Three Visits with Atraxa out, one black source and Yawgmoth, Thran
// Physician's {B}{B} in hand. Canopy Vista is a third white source;
// Overgrown Tomb is the second black one Yawgmoth needs.
func TestALandSearchFillsTheColourACardIsShortOf(t *testing.T) {
	seat := newSeat(0, withLife(9), withHand(
		creature(cardID(1), 0, "Yawgmoth, Thran Physician", 2, 4, func(c *protocol.CardView) { c.ManaCost = "{2}{B}{B}" }),
	))
	bf := []protocol.CardView{
		creature(cardID(999), 0, "Atraxa, Praetors' Voice", 4, 4, func(c *protocol.CardView) {
			c.ManaCost, c.IsCommander = "{G}{W}{U}{B}", true
		}),
		tappedCard(manaLand(cardID(20), 0, "Plains", "Basic Land — Plains", "{W}")),
		tappedCard(manaLand(cardID(21), 0, "Island", "Basic Land — Island", "{U}")),
		manaLand(cardID(22), 0, "Swamp", "Basic Land — Swamp", "{B}"),
		tappedCard(manaLand(cardID(23), 0, "Forest", "Basic Land — Forest", "{G}")),
		manaLand(cardID(24), 0, "Hallowed Fountain", "Land — Plains Island", "{W|U}"),
		tappedCard(manaLand(cardID(25), 0, "Temple Garden", "Land — Forest Plains", "{G|W}")),
		manaLand(cardID(26), 0, "Breeding Pool", "Land — Forest Island", "{G|U}"),
	}
	vista := withEntry(manaLand(cardID(10), 0, "Canopy Vista", "Land — Forest Plains", "{G|W}"), "untapped")
	tomb := withEntry(manaLand(cardID(11), 0, "Overgrown Tomb", "Land — Swamp Forest", "{B|G}"), "pay_life")
	in := searchFor(t, seat, bf, vista, tomb)
	wantFirst(t, heuristic.New(), in, "take Overgrown Tomb")
	if got := chose(t, in, decide(t, searchColorSum(), in)); got != "take Canopy Vista" {
		t.Errorf("SearchFillsShortColor off chose %q, want judged33's Canopy Vista", got)
	}
}

// judged-9d38fcd0-1535-s1 (seed 861401, wubrg-dragons, turn 30): Farseek
// with The Ur-Dragon in the command zone and Ziatora in hand. White,
// blue, black and green come from two lands each; red from one
// Mountain.
// Raffine's Tower makes three colours the deck has; Sacred Foundry the
// red it has least of.
func TestALandSearchWeighsTheScarceColourOverThreeItHas(t *testing.T) {
	seat := newSeat(0, withHand(
		creature(cardID(1), 0, "Ziatora, the Incinerator", 6, 6, func(c *protocol.CardView) { c.ManaCost = "{3}{B}{R}{G}" }),
	))
	seat.Command = protocol.ZoneView{Kind: "command", Count: 1, Cards: []protocol.CardView{
		creature(cardID(998), 0, "The Ur-Dragon", 10, 10, func(c *protocol.CardView) {
			c.ManaCost, c.IsCommander = "{4}{W}{U}{B}{R}{G}", true
		}),
	}}
	bf := []protocol.CardView{
		manaLand(cardID(20), 0, "Mountain", "Basic Land — Mountain", "{R}"),
		manaLand(cardID(21), 0, "Watery Grave", "Land — Island Swamp", "{U|B}"),
		manaLand(cardID(22), 0, "Godless Shrine", "Land — Plains Swamp", "{W|B}"),
		manaLand(cardID(23), 0, "Hallowed Fountain", "Land — Plains Island", "{W|U}"),
		manaLand(cardID(24), 0, "Forest", "Basic Land — Forest", "{G}"),
		manaLand(cardID(25), 0, "Forest", "Basic Land — Forest", "{G}"),
	}
	tower := withEntry(manaLand(cardID(10), 0, "Raffine's Tower", "Land — Plains Island Swamp", "{W|U|B}"), "tapped")
	foundry := withEntry(manaLand(cardID(11), 0, "Sacred Foundry", "Land — Mountain Plains", "{R|W}"), "tapped")
	in := searchFor(t, seat, bf, tower, foundry)
	wantFirst(t, heuristic.New(), in, "take Sacred Foundry")
	if got := chose(t, in, decide(t, searchColorSum(), in)); got != "take Raffine's Tower" {
		t.Errorf("SearchFillsShortColor off chose %q, want judged33's Raffine's Tower", got)
	}
}

// judged-5cc7c03c-972-s3 (seed 861310, dsc-jump-scare, turn 21): Rampant
// Growth with Titania, Nature's Force out and an Island already in
// hand. The blue spells in hand are paid; a Forest makes a 5/3.
func TestALandSearchTakesTheSubtypeABoardPayoffWants(t *testing.T) {
	seat := newSeat(0, withHand(
		spell(cardID(1), 0, "Counterspell", "{U}{U}"),
		manaLand(cardID(2), 0, "Island", "Basic Land — Island", "{U}"),
	))
	bf := []protocol.CardView{
		titania(),
		manaLand(cardID(20), 0, "Island", "Basic Land — Island", "{U}"),
		manaLand(cardID(21), 0, "Forest", "Basic Land — Forest", "{G}"),
		manaLand(cardID(23), 0, "Forest", "Basic Land — Forest", "{G}"),
		manaLand(cardID(24), 0, "Forest", "Basic Land — Forest", "{G}"),
	}
	is := manaLand(cardID(10), 0, "Island", "Basic Land — Island", "{U}")
	fo := manaLand(cardID(11), 0, "Forest", "Basic Land — Forest", "{G}")
	in := searchFor(t, seat, bf, is, fo)
	wantFirst(t, heuristic.New(), in, "take Forest")
	if got := chose(t, in, decide(t, searchColorSum(), in)); got != "take Island" {
		t.Errorf("SearchFillsShortColor off chose %q, want judged33's Island", got)
	}
}

// A land that makes a colour no card asks for earns no short-colour
// bonus: with Counterspell's {U}{U} paid by two Islands, a Swamp is not
// preferred over a second Island for being a new colour.
func TestALandSearchGivesNoShortBonusToAnUnaskedColour(t *testing.T) {
	seat := newSeat(0, withHand(spell(cardID(1), 0, "Counterspell", "{U}{U}"),
		spell(cardID(2), 0, "Dig Through Time", "{6}{U}{U}")))
	bf := []protocol.CardView{
		manaLand(cardID(20), 0, "Island", "Basic Land — Island", "{U}"),
	}
	is := manaLand(cardID(10), 0, "Island", "Basic Land — Island", "{U}")
	sw := manaLand(cardID(11), 0, "Swamp", "Basic Land — Swamp", "{B}")
	in := searchFor(t, seat, bf, sw, is)
	wantFirst(t, heuristic.New(), in, "take Island")
}
