package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// landfall_first_test.go — #6765, Config.LandfallPayoffFirst
// (landfall_first.go): judged-fcb9299d-1260-s3 played Blood Crypt
// (+8.03) before Valakut Exploration (+1.50), so the land paid the
// payoff nothing that turn.

// payoffBeforeLand is seat 0's precombat main with `lands` Mountains, a
// Mountain in hand, the landfall payoff `payoff` on offer, and `extra`
// in hand.
func payoffBeforeLand(t *testing.T, lands int, payoff protocol.CardView, extra ...protocol.CardView) aiseat.Input {
	t.Helper()
	mountain := land(cardID(30), 0)
	hand := append([]protocol.CardView{mountain, payoff}, extra...)
	v := newView(
		[]protocol.PlayerView{
			newSeat(0, withHand(hand...)),
			newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4)),
		},
		withBattlefield(manaLands(lands, 0, 100)...),
		withTurn(9, 0, "precombat_main"),
	)
	cast := func(c protocol.CardView) legal.Move {
		m := castMove(t, 0, c.InstanceID, "Cast "+c.Name)
		m.Cost = &legal.MoveCost{Mana: c.ManaCost}
		return m
	}
	moves := []legal.Move{passMove(0), landMove(t, 0, mountain.InstanceID), cast(payoff)}
	for _, c := range extra {
		if manaValueOf(c) <= lands {
			moves = append(moves, cast(c))
		}
	}
	return input(0, v, moves...)
}

func manaValueOf(c protocol.CardView) int {
	n := 0
	for _, r := range c.ManaCost {
		switch {
		case r >= '0' && r <= '9':
			n += int(r - '0')
		case r == 'R' || r == 'G' || r == 'B' || r == 'U' || r == 'W' || r == 'C':
			n++
		}
	}
	return n
}

// landfallEnchantment is a {2}{R} enchantment whose landfall row deals 1
// damage to each opponent.
func landfallEnchantment() protocol.CardView {
	c := creature(cardID(22), 0, "Landfall Furnace", 0, 0)
	c.TypeLine, c.ManaCost, c.Power, c.Toughness = "Enchantment", "{2}{R}", 0, 0
	return withLandfallPayoff(c, protocol.LandfallPayoffView{DamageEachOpponent: 1})
}

func TestLandfallPayoffIsCastBeforeTheLand(t *testing.T) {
	in := payoffBeforeLand(t, 4, courser(cardID(22), 0))
	off := withConfig(func(c *heuristic.Config) { c.LandfallPayoffFirst = false })
	if d := decide(t, off, in); in.Moves[d.Index].Kind != legal.KindLand {
		t.Fatalf("back-out chose %q; want it to reproduce the land before the payoff", chose(t, in, d))
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Cast Courser of Kruphix" {
		t.Errorf("chose %q (%s); want Courser cast before the land", got, d.Reason)
	}
}

// A noncreature payoff too (Valakut Exploration's shape).
func TestLandfallEnchantmentIsCastBeforeTheLand(t *testing.T) {
	in := payoffBeforeLand(t, 4, landfallEnchantment())
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Cast Landfall Furnace" {
		t.Errorf("chose %q (%s); want the payoff cast before the land", got, d.Reason)
	}
}

// When the payoff's mana would leave the turn's biggest other cast
// unpaid even with the land, the land goes first as before.
func TestLandfallPayoffFirstKeepsTheBiggestCast(t *testing.T) {
	big := creature(cardID(23), 0, "Five Drop", 5, 5)
	big.TypeLine, big.ManaCost = "Creature — Giant", "{4}{R}"
	in := payoffBeforeLand(t, 5, courser(cardID(22), 0), big)
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got == "Cast Courser of Kruphix" {
		t.Errorf("chose %q (%s); want the land or the five-drop, Courser first leaves three of six mana", got, d.Reason)
	}
}

// A permanent with no landfall row is not moved ahead of the land.
func TestNoLandfallRowKeepsTheLandFirst(t *testing.T) {
	bear := creature(cardID(22), 0, "Hill Giant", 3, 3)
	bear.TypeLine, bear.ManaCost = "Creature — Giant", "{2}{R}"
	in := payoffBeforeLand(t, 4, bear)
	d := decide(t, heuristic.New(), in)
	if in.Moves[d.Index].Kind != legal.KindLand {
		t.Errorf("chose %q (%s); want the land first, Hill Giant has no landfall row", chose(t, in, d), d.Reason)
	}
}

// #6765, Config.LandfallPayoffBySpend: the biggest other card the turn
// could cast (a six-drop) no longer keeps the payoff behind the land when
// the bot can cast the payoff and a three-drop in either order, six mana
// value both ways.
func TestLandfallPayoffFirstBySpend(t *testing.T) {
	giant := creature(cardID(23), 0, "Hill Giant", 3, 3)
	giant.TypeLine, giant.ManaCost = "Creature — Giant", "{2}{R}"
	big := creature(cardID(24), 0, "Six Drop", 6, 6)
	big.TypeLine, big.ManaCost = "Creature — Giant", "{5}{R}"
	in := payoffBeforeLand(t, 5, landfallEnchantment(), giant, big)
	off := withConfig(func(c *heuristic.Config) { c.LandfallPayoffBySpend = false })
	if d := decide(t, off, in); chose(t, in, d) == "Cast Landfall Furnace" {
		t.Fatalf("back-out chose %q; want the biggest-cast guard to keep the payoff behind the land", chose(t, in, d))
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Cast Landfall Furnace" {
		t.Errorf("chose %q (%s); want the payoff cast before the land", got, d.Reason)
	}
}

// When the payoff first costs the turn mana value, the land goes first:
// six mana with the land casts the four-drop, and the payoff first
// leaves three, which casts nothing more.
func TestLandfallPayoffBySpendKeepsTheBiggerTurn(t *testing.T) {
	four := creature(cardID(23), 0, "Four Drop", 4, 4)
	four.TypeLine, four.ManaCost = "Creature — Giant", "{3}{R}"
	in := payoffBeforeLand(t, 5, landfallEnchantment(), four)
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got == "Cast Landfall Furnace" {
		t.Errorf("chose %q (%s); want the land or the four-drop first", got, d.Reason)
	}
}

// The payoff's own landfall mana counts when it goes first (Lotus Cobra,
// lands7's W003, jund-landfall round 2): two Mountains and a Mountain in
// hand cast the Cobra, and the land then makes two mana for a two-drop.
func TestLandfallManaPayoffFirstCountsItsOwnMana(t *testing.T) {
	cobra := creature(cardID(22), 0, "Lotus Cobra", 2, 1)
	cobra.TypeLine, cobra.ManaCost = "Creature — Snake", "{1}{R}"
	cobra = withLandfallPayoff(cobra, protocol.LandfallPayoffView{Mana: 1})
	two := creature(cardID(23), 0, "Two Drop", 2, 2)
	two.TypeLine, two.ManaCost = "Creature — Bear", "{1}{R}"
	in := payoffBeforeLand(t, 2, cobra, two)
	// The Cobra is also the best-priced cast, which #7379's
	// LandfallPayoffBestCast casts first on its own.
	off := withConfig(func(c *heuristic.Config) { c.LandfallPayoffBySpend, c.LandfallPayoffBestCast = false, false })
	if got := chose(t, in, decide(t, off, in)); got == "Cast Lotus Cobra" {
		t.Fatalf("back-out chose %q; want the land first without the spend search", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Cast Lotus Cobra" {
		t.Errorf("chose %q (%s); want Lotus Cobra before the land", got, d.Reason)
	}
}
