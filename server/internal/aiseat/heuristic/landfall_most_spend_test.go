package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// landfall_most_spend_test.go — #7995, Config.LandfallPayoffMostSpend
// (landfall_first.go). bot75's seed 7507304 turn 6 in small: six lands, a
// land in hand, and three landfall payoffs. The dearest (Bristly Bill's
// shape) went first, then Courser, and the one whose landfall adds mana
// (Nissa, Resurgent Animist's shape) stayed in hand. Nissa first, the
// land's Nissa mana pays for the other two: eight mana value, not five.
func threePayoffs(t *testing.T) (bill, courserLike, nissa protocol.CardView) {
	t.Helper()
	bill = creature(cardID(22), 0, "Counter Sower", 4, 4)
	bill.TypeLine, bill.ManaCost = "Creature — Plant", "{1}{R}"
	bill = withLandfallPayoff(bill, protocol.LandfallPayoffView{TargetCounters: 1})
	courserLike = courser(cardID(23), 0)
	courserLike.ManaCost = "{1}{R}{R}"
	nissa = creature(cardID(24), 0, "Mana Animist", 1, 1)
	nissa.TypeLine, nissa.ManaCost = "Creature — Elf", "{2}{R}"
	nissa = withLandfallPayoff(nissa, protocol.LandfallPayoffView{Mana: 1})
	return bill, courserLike, nissa
}

func TestLandfallManaPayoffGoesFirstWhenItSpendsMore7995(t *testing.T) {
	bill, courserLike, nissa := threePayoffs(t)
	in := payoffBeforeLand(t, 6, bill, courserLike, nissa)
	off := withConfig(func(c *heuristic.Config) { c.LandfallPayoffMostSpend = false })
	if got := chose(t, in, decide(t, off, in)); got != "Cast Counter Sower" {
		t.Fatalf("back-out chose %q; want the dearest payoff first, as in the game", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Cast Mana Animist" {
		t.Errorf("chose %q (%s); want the landfall-mana payoff first", got, d.Reason)
	}
}

// With mana for all three before the land, the order spends the same, so
// the price decides as before.
func TestLandfallPayoffMostSpendKeepsThePriceOnATie7995(t *testing.T) {
	bill, courserLike, nissa := threePayoffs(t)
	in := payoffBeforeLand(t, 8, bill, courserLike, nissa)
	off := withConfig(func(c *heuristic.Config) { c.LandfallPayoffMostSpend = false })
	want := chose(t, in, decide(t, off, in))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != want {
		t.Errorf("chose %q; want %q, the switch-off choice, when every order spends the same", got, want)
	}
}
