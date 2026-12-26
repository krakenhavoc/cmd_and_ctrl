package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// stormAfter is stormOrCreature with mana for one cast and the turn's
// spells cast so far: mine by seat 0 and theirs by seat 1.
func stormAfter(t *testing.T, mine, theirs int) aiseat.Input {
	t.Helper()
	in := stormOrCreature(t, 3, 1, creature(cardID(2), 0, "Bear", 2, 2))
	in.View.Seats[0].SpellsCastThisTurn = mine
	in.View.Seats[1].SpellsCastThisTurn = theirs
	return in
}

func withoutStormCopies() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceStormCopies = false
	return heuristic.NewWithConfig(c)
}

// #8334: seed 13800003 round 15 in small. Grapeshot at storm 3 (spells
// from both seats) is priced above Grapeshot as the turn's first spell,
// and the switch off prices the two alike.
func TestStormCastIsPricedByItsCopies(t *testing.T) {
	first, third := valueOfMove(t, heuristic.New(), stormAfter(t, 0, 0), 1), valueOfMove(t, heuristic.New(), stormAfter(t, 2, 1), 1)
	if third <= first {
		t.Errorf("Grapeshot at storm 3 scored %.2f, as the first spell %.2f; want the copies priced", third, first)
	}
	if off0, off3 := valueOfMove(t, withoutStormCopies(), stormAfter(t, 0, 0), 1), valueOfMove(t, withoutStormCopies(), stormAfter(t, 2, 1), 1); off0 != off3 {
		t.Errorf("switch off: %.2f at storm 0, %.2f at storm 3; want one price", off0, off3)
	}
	if on, off := first, valueOfMove(t, withoutStormCopies(), stormAfter(t, 0, 0), 1); on != off {
		t.Errorf("at storm 0 the switch changed the price: %.2f on, %.2f off", on, off)
	}
}

// With mana for one cast and an opponent on 5, the Beast is taken as the
// turn's first spell and Grapeshot at storm 4 (five damage) over it. The
// switch off keeps the Beast.
func TestStormCastAtACountBeatsTheCreature(t *testing.T) {
	at := func(n int) aiseat.Input {
		in := stormOrCreature(t, 3, 1, creature(cardID(2), 0, "Beast", 3, 3))
		in.View.Seats[1].Life = 5
		in.View.Seats[0].SpellsCastThisTurn = n
		return in
	}
	off := heuristic.DefaultConfig()
	off.PriceStormCopies = false
	if got := topChosenLabel(t, heuristic.DefaultConfig(), at(0)); got != "Cast Beast" {
		t.Errorf("chose %q as the turn's first spell; want the Beast", got)
	}
	if got := topChosenLabel(t, heuristic.DefaultConfig(), at(4)); got != "Cast Grapeshot targeting Seat1" {
		t.Errorf("chose %q at storm 4; want Grapeshot", got)
	}
	if got := topChosenLabel(t, off, at(4)); got != "Cast Beast" {
		t.Errorf("switch off chose %q at storm 4; want the Beast (one copy's price)", got)
	}
}

// A spell without storm is priced the same whatever the count.
func TestSpellWithoutStormIgnoresTheCount(t *testing.T) {
	plain := func(n int) aiseat.Input {
		in := stormOrCreature(t, 3, 0, creature(cardID(2), 0, "Bear", 2, 2))
		in.View.Seats[0].SpellsCastThisTurn = n
		return in
	}
	if a, b := valueOfMove(t, heuristic.New(), plain(0), 1), valueOfMove(t, heuristic.New(), plain(4), 1); a != b {
		t.Errorf("a spell without storm scored %.2f at 0 spells and %.2f at 4", a, b)
	}
}
