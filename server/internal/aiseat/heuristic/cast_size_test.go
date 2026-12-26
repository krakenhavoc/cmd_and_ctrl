package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cast_size_test.go is #7653's Config.PriceCountedBodies
// (judged-0c1c7067-1034-s1, Pyrogoyf).

func withGraveyardTypes(types ...string) seatOpt {
	return func(p *protocol.PlayerView) {
		for i, tl := range types {
			c := spell(cardID(800+i), 1, "Card", "{1}")
			c.TypeLine = tl
			p.Graveyard.Cards = append(p.Graveyard.Cards, c)
		}
		p.Graveyard.Count = len(p.Graveyard.Cards)
	}
}

func TestCastCountsItsSize(t *testing.T) {
	goyf := creature(cardID(1), 0, "Goyf", 0, 0, func(c *protocol.CardView) {
		c.ManaCost = "{3}{R}"
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "static",
			Label: "Power is equal to the number of card types among cards in all graveyards, and its toughness is that number plus 1."}}
	})
	lumra := creature(cardID(1), 0, "Lumra", 0, 0, func(c *protocol.CardView) {
		c.ManaCost = "{3}{R}"
		c.Purpose = &protocol.PurposeView{SizeCounts: "land"}
	})
	nemesis := creature(cardID(2), 0, "Nemesis", 2, 4, func(c *protocol.CardView) { c.ManaCost = "{3}{R}" })
	off := heuristic.DefaultConfig()
	off.PriceCountedBodies = false
	price := func(pol *heuristic.Policy, c protocol.CardView, graves ...string) (counted, plain float64) {
		v := newView([]protocol.PlayerView{newSeat(0, withHand(c, nemesis)), newSeat(1, withGraveyardTypes(graves...))},
			withBattlefield(forests(4, 20)...), withTurn(9, 0, "precombat_main"))
		a, b := castMove(t, 0, cardID(1), "Cast counted"), castMove(t, 0, cardID(2), "Cast Nemesis")
		return valueOf(t, pol, v, 1, passMove(0), a, b), valueOf(t, pol, v, 2, passMove(0), a, b)
	}
	four := []string{"Legendary Creature — Human", "Instant", "Sorcery", "Basic Land — Plains", "Creature — Dog"}
	for _, tc := range []struct {
		name   string
		card   protocol.CardView
		graves []string
	}{{"card types in graveyards", goyf, four}, {"lands", lumra, nil}} {
		if c, n := price(heuristic.New(), tc.card, tc.graves...); c <= n {
			t.Errorf("%s: a counted 4-power body scored %.2f, want more than a 2/4's %.2f", tc.name, c, n)
		}
		if c, n := price(heuristic.NewWithConfig(off), tc.card, tc.graves...); c >= n {
			t.Errorf("%s: with PriceCountedBodies off it scored %.2f against %.2f; the test no longer shows the difference", tc.name, c, n)
		}
	}
	if c, n := price(heuristic.New(), goyf, "Instant"); c >= n {
		t.Errorf("with one card type a 1/2 scored %.2f, want less than a 2/4's %.2f", c, n)
	}
}

// #8451: Necrogoyf's */4 counts the creature cards in all graveyards for
// its power and keeps its printed toughness.
func TestCastCountsAPowerOnlySize(t *testing.T) {
	goyf := creature(cardID(1), 0, "Necrogoyf", 0, 4, func(c *protocol.CardView) {
		c.ManaCost = "{3}{B}{B}"
		c.Purpose = &protocol.PurposeView{SizeCounts: "all_graveyards_creature"}
	})
	nemesis := creature(cardID(2), 0, "Nemesis", 2, 4, func(c *protocol.CardView) { c.ManaCost = "{3}{B}{B}" })
	creatures := make([]string, 20)
	for i := range creatures {
		creatures[i] = "Creature — Zombie"
	}
	off := heuristic.DefaultConfig()
	off.PriceCountedPower = false
	price := func(pol *heuristic.Policy, graves ...string) (counted, plain float64) {
		v := newView([]protocol.PlayerView{newSeat(0, withHand(goyf, nemesis)), newSeat(1, withGraveyardTypes(graves...))},
			withBattlefield(forests(5, 20)...), withTurn(9, 0, "precombat_main"))
		a, b := castMove(t, 0, cardID(1), "Cast Necrogoyf"), castMove(t, 0, cardID(2), "Cast Nemesis")
		return valueOf(t, pol, v, 1, passMove(0), a, b), valueOf(t, pol, v, 2, passMove(0), a, b)
	}
	if c, n := price(heuristic.New(), creatures...); c <= n {
		t.Errorf("a 20/4 Necrogoyf scored %.2f, want more than a 2/4's %.2f", c, n)
	}
	if c, n := price(heuristic.NewWithConfig(off), creatures...); c >= n {
		t.Errorf("with PriceCountedPower off it scored %.2f against %.2f; the test no longer shows the difference", c, n)
	}
	if c, n := price(heuristic.New(), "Instant"); c >= n {
		t.Errorf("with no creature card in a graveyard a 0/4 scored %.2f, want less than a 2/4's %.2f", c, n)
	}
}
