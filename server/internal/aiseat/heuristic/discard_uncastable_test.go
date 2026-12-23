package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// discard_uncastable_test.go is Config.DiscardSeesUncastable
// (discard_uncastable.go, #7242), from #3615's windows
// judged-520d49c6-507-s1 (Eldrazi Confluence's {C}{C}) and
// judged-e772f1dc-2289-s3 (Shamanic Revelation past the library).

func missesUncastable() heuristic.Config {
	c := heuristic.DefaultConfig()
	c.DiscardSeesUncastable = false
	return c
}

// confluenceDiscard is seat 0 on two Islands, two Swamps and `extra`,
// discarding Eldrazi Confluence or a four-mana sorcery its lands cast.
func confluenceDiscard(t *testing.T, extra ...protocol.CardView) aiseat.Input {
	t.Helper()
	in := ownDiscard(t, 40, 0,
		spell(cardID(1), 0, "Deep Freeze", "{2}{U}"),
		spell(cardID(2), 0, "Eldrazi Confluence", "{2}{C}{C}"))
	in.View.Battlefield.Cards = append([]protocol.CardView{
		manaLand(cardID(100), 0, "Island", "Basic Land — Island", "{U}"),
		manaLand(cardID(101), 0, "Island", "Basic Land — Island", "{U}"),
		manaLand(cardID(102), 0, "Swamp", "Basic Land — Swamp", "{B}"),
		manaLand(cardID(103), 0, "Swamp", "Basic Land — Swamp", "{B}"),
	}, extra...)
	return in
}

// Islands and Swamps can't pay {C}{C}: Eldrazi Confluence is the discard.
func TestDiscardPitchesTheSpellItsLandsCannotPayColourlessFor(t *testing.T) {
	in := confluenceDiscard(t)
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(missesUncastable()), in)); got != "discard Deep Freeze" {
		t.Fatalf("DiscardSeesUncastable off chose %q, want the old answer: the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "discard Eldrazi Confluence" {
		t.Errorf("chose %q, want Eldrazi Confluence, whose {C}{C} no land makes", got)
	}
}

// Sources of colourless mana pay it: one rock that makes {C}{C}, two
// painland rows, or two lands whose output the view leaves out.
func TestDiscardKeepsTheColourlessSpellItCanPayFor(t *testing.T) {
	unread := func(id string) protocol.CardView {
		return manaLand(id, 0, "Urza's Tower", "Land — Urza's Tower", "")
	}
	for name, extra := range map[string][]protocol.CardView{
		"one {C}{C} source": {manaLand(cardID(110), 0, "Ancient Tomb", "Land", "{C}{C}")},
		"two {C} sources": {manaLand(cardID(110), 0, "Wastes", "Basic Land", "{C}"),
			manaLand(cardID(111), 0, "Wastes", "Basic Land", "{C}")},
		"two unread sources": {unread(cardID(110)), unread(cardID(111))},
	} {
		in := confluenceDiscard(t, extra...)
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != "discard Deep Freeze" {
			t.Errorf("%s: chose %q, want Eldrazi Confluence kept", name, got)
		}
	}
}

// revelationDiscard is seat 0 with six creatures and `library` cards,
// discarding Shamanic Revelation or Counterspell.
func revelationDiscard(t *testing.T, library int, opts ...seatOpt) aiseat.Input {
	t.Helper()
	revelation := spell(cardID(1), 0, "Shamanic Revelation", "{3}{G}{G}")
	revelation.Purpose = &protocol.PurposeView{DrawsCounted: "creatures"}
	in := ownDiscard(t, 40, 8, revelation, spell(cardID(2), 0, "Counterspell", "{U}{U}"))
	for i := 0; i < 6; i++ {
		in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, creature(cardID(200+i), 0, "Bear", 2, 2))
	}
	in.View.Seats[0].Library.Count = library
	for _, o := range opts {
		o(&in.View.Seats[0])
	}
	return in
}

// Six creatures and five cards of library: the draw loses the game.
func TestDiscardPitchesTheDrawThatWouldDeckIt(t *testing.T) {
	in := revelationDiscard(t, 5)
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(missesUncastable()), in)); got != "discard Counterspell" {
		t.Fatalf("DiscardSeesUncastable off chose %q, want the old answer: the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "discard Shamanic Revelation" {
		t.Errorf("chose %q, want Shamanic Revelation, which draws past the library", got)
	}
}

// A library that covers the draw, or a seat an empty draw can't beat,
// keeps it.
func TestDiscardKeepsTheDrawItCanSurvive(t *testing.T) {
	for name, in := range map[string]aiseat.Input{
		"library covers it": revelationDiscard(t, 6),
		"can't lose to it":  revelationDiscard(t, 5, withCantLose("empty_draw")),
	} {
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != "discard Counterspell" {
			t.Errorf("%s: chose %q, want Shamanic Revelation kept", name, got)
		}
	}
}
