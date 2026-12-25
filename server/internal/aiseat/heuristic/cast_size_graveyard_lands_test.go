package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestCastCountsLandsAndGraveyardLands is #8292: Multani, Yavimaya's
// Avatar declares SizeCounts "land_and_graveyard_land", so on four lands
// with two land cards in its controller's graveyard it is priced as a 6/6
// and over a 5/5 for the same mana. With no graveyard land it is a 4/4 and
// is not. With PriceCountedBodies off it is the 0/0 the view shows.
func TestCastCountsLandsAndGraveyardLands(t *testing.T) {
	multani := creature(cardID(1), 0, "Multani", 0, 0, func(c *protocol.CardView) {
		c.ManaCost = "{3}{G}"
		c.Purpose = &protocol.PurposeView{SizeCounts: "land_and_graveyard_land"}
	})
	nemesis := creature(cardID(2), 0, "Nemesis", 5, 5, func(c *protocol.CardView) { c.ManaCost = "{3}{G}" })
	off := heuristic.DefaultConfig()
	off.PriceCountedBodies = false
	price := func(pol *heuristic.Policy, graveLands int) (counted, plain float64) {
		var graves []string
		for i := 0; i < graveLands; i++ {
			graves = append(graves, "Basic Land — Forest")
		}
		v := newView([]protocol.PlayerView{newSeat(0, withHand(multani, nemesis), withGraveyardTypes(graves...)), newSeat(1)},
			withBattlefield(forests(4, 20)...), withTurn(9, 0, "precombat_main"))
		a, b := castMove(t, 0, cardID(1), "Cast counted"), castMove(t, 0, cardID(2), "Cast Nemesis")
		return valueOf(t, pol, v, 1, passMove(0), a, b), valueOf(t, pol, v, 2, passMove(0), a, b)
	}
	if c, n := price(heuristic.New(), 2); c <= n {
		t.Errorf("four lands and two graveyard lands: Multani scored %.2f, want more than a 5/5's %.2f", c, n)
	}
	if c, n := price(heuristic.New(), 0); c >= n {
		t.Errorf("four lands and no graveyard land: a 4/4 scored %.2f, want less than a 5/5's %.2f", c, n)
	}
	if c, n := price(heuristic.NewWithConfig(off), 2); c >= n {
		t.Errorf("with PriceCountedBodies off Multani scored %.2f against %.2f; the test no longer shows the difference", c, n)
	}
}
