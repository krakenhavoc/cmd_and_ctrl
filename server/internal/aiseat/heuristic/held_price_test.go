package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// held_price_test.go is tap92's Config.HeldPriceNow (#9666): a held
// counterspell is priced at the engine's `cast_prices` for it, not at its
// printed cost.

func withoutHeldPriceNow() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.HeldPriceNow = false
	return heuristic.NewWithConfig(c)
}

// guardTable is killGuardTable (kill_guard_test.go) with `lands` lands,
// a {2}{R} Ogre and the Counterspell priced at `price` ("" for none): the
// three 4/4s kill the last opponent next turn, so the counter is worth
// holding over the Ogre whenever the Ogre would spend its mana.
func guardTable(t *testing.T, lands int, price string) aiseat.Input {
	t.Helper()
	in := killGuardTable(t, 7, 0)
	in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, manaLands(lands-4, 0, 200)...)
	for i := range in.View.Seats[0].Hand.Cards {
		c := &in.View.Seats[0].Hand.Cards[i]
		switch c.Name {
		case "Ogre":
			c.ManaCost = "{2}{R}"
		case "Counterspell":
			if price != "" {
				c.CastPrices = []protocol.CastPriceView{{Cost: price}}
			}
		}
	}
	return in
}

// Five lands and an opponent's Thalia, Guardian of Thraben: Counterspell
// costs {1}{R}{R}. The Ogre leaves two lands, which used to read as the
// counter's {R}{R}, so the bot cast it and could not counter. It now
// holds the three lands.
func TestHeldCounterspellIsPricedUnderThalia(t *testing.T) {
	in := guardTable(t, 5, "{1}{R}{R}")
	if got := chose(t, in, decide(t, withoutHeldPriceNow(), in)); got != "Cast Ogre" {
		t.Fatalf("without HeldPriceNow the heuristic chose %q: the test shows nothing", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" || !strings.Contains(d.Reason, "Counterspell") {
		t.Errorf("chose %q (%q), want a pass that holds Counterspell's three lands", got, d.Reason)
	}
}

// With no price stamped (no modifier on the board) the printed cost
// stands, and the Ogre leaves the counter's two lands.
func TestHeldCounterspellWithNoPriceReadsThePrintedCost(t *testing.T) {
	in := guardTable(t, 5, "")
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Ogre" {
		t.Errorf("chose %q, want the Ogre, which leaves the counterspell's mana", got)
	}
}

// Under the bot's own Medallion the counter costs {R}: four lands cast
// the Ogre and keep it, where the printed {R}{R} read as one land short
// and the bot passed with the Ogre in hand.
func TestHeldCounterspellIsPricedUnderAMedallion(t *testing.T) {
	in := guardTable(t, 4, "{R}")
	if got := chose(t, in, decide(t, withoutHeldPriceNow(), in)); got != "Pass priority" {
		t.Fatalf("without HeldPriceNow the heuristic chose %q: the test shows nothing", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Cast Ogre" {
		t.Errorf("chose %q (%q), want the Ogre, which leaves the counter's one land", got, d.Reason)
	}
}
