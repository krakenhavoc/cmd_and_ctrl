package draft

import (
	"slices"
	"strconv"
	"testing"
)

// #9450: a hybrid symbol is paid by either of its colours (CR 107.4e), so
// a deck that has one of them can play the card.

func TestWhichHybridCostsADeckPays(t *testing.T) {
	const w, u, b, r, g = 0, 1, 2, 3, 4
	for _, tc := range []struct {
		cost string
		deck []int
		want bool
	}{
		{"{1}{W/B}{W/B}", []int{w, r}, true},
		{"{1}{W/B}{W/B}", []int{u, r}, false},
		{"{W/B}{G}", []int{w, r}, false},
		{"{W/B}{G}", []int{b, g}, true},
		{"{G/W/P}", []int{w, r}, true},
		// One of three goes to generic mana; two would.
		{"{2/W}{2/B}{2/G}", []int{w, b}, true},
		{"{2/W}{2/B}{2/G}", []int{w, r}, false},
		// Not hybrid: the card's colours decide.
		{"{W}{B}", []int{w, b}, false},
		{"{3}", []int{w, b}, false},
		{"", []int{w, b}, false},
	} {
		if got := hybridPaidBy(tc.cost, tc.deck); got != tc.want {
			t.Errorf("%s in %v: %v, want %v", tc.cost, tc.deck, got, tc.want)
		}
	}
	gold := rated{c: Card{ManaCost: "{W}{B}"}, colours: []int{w, b}}
	if onlyIn(gold, w, r) || !onlyIn(gold, w, b) {
		t.Error("a gold card needs both of its colours")
	}
	if got := pips("{1}{W/B}{W/B}", w, r); got != [5]float64{w: 2} {
		t.Errorf("a white-red deck pays {1}{W/B}{W/B} with %v", got)
	}
	// Two symbols of a splash, not one.
	if got := pips("{U/R}{U/R}", w, b, u)[u]; got != 2 {
		t.Errorf("splashing blue, {U/R}{U/R} needs %v blue", got)
	}
}

func TestBuildDeckPlaysAHybridCardItCanCast(t *testing.T) {
	fx := loadBotFixture(t)
	hybrids := func(cost string, colours ...string) []Card {
		var out []Card
		for i := range 4 {
			c := fx.card(t, "C2 Fixture White Cub", "h"+strconv.Itoa(i))
			c.ManaCost, c.Colors = cost, colours
			out = append(out, c)
		}
		return out
	}
	var pool []Card
	pool = append(pool, repeatCards(fx, t, "w", 10, "C2 Fixture White Cub")...)
	pool = append(pool, repeatCards(fx, t, "u", 9, "C2 Fixture Blue Cub")...)
	for _, tc := range []struct {
		name  string
		extra []Card
		want  bool
	}{
		{"hybrid", hybrids("{W/B}{W/B}", "W", "B"), true},
		{"gold", hybrids("{W}{B}{B}", "W", "B"), false},
	} {
		all := append(slices.Clone(pool), tc.extra...)
		main, lands := fx.rater.BuildDeck(all, nil, 1)
		checkLegal(t, all, nil, main, lands)
		for _, c := range tc.extra {
			if slices.Contains(main, c.ID) != tc.want {
				t.Errorf("%s: %s %s in the deck: %v, want %v", tc.name, c.ID, c.ManaCost, !tc.want, tc.want)
			}
		}
		if lands["Swamp"] != 0 {
			t.Errorf("%s: %d Swamps in a white-blue deck", tc.name, lands["Swamp"])
		}
	}
}
