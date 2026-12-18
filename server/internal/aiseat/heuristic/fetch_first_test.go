package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// fetch_first_test.go — #6903: a fetch land whose land enters untapped is
// cracked before the turn's casts, so the next window counts its mana.
// judged-62464427-713-s2: Jegantha cast with Flooded Strand uncracked, one
// mana short of a discounted Tiamat.

// fetchAndCast is seat 0's precombat main with five Mountains, Misty
// Rainforest putting `untapped` of its one land onto the battlefield
// untapped, a 3/3 for {2}{R} on offer and a six-drop in hand that five
// mana cannot cast, plus `extra` in hand.
func fetchAndCast(t *testing.T, untapped int, extra ...protocol.CardView) aiseat.Input {
	t.Helper()
	misty := fetchLand(cardID(1), 1)
	misty.ActivatedAbilities[0].Purpose.LandsUntapped = untapped
	misty.AbilityRows = []protocol.AbilityRowView{{Kind: "activated", Label: mistyLabel, Purpose: misty.ActivatedAbilities[0].Purpose}}
	bear := creature(cardID(20), 0, "Hill Giant", 3, 3)
	bear.TypeLine, bear.ManaCost = "Creature — Giant", "{2}{R}"
	v := newView(
		[]protocol.PlayerView{
			newSeat(0, withHand(append([]protocol.CardView{bear, sixDrop()}, extra...)...), landPlayed(1)),
			newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4)),
		},
		withBattlefield(append([]protocol.CardView{misty}, manaLands(5, 0, 100)...)...),
		withTurn(9, 0, "precombat_main"),
	)
	fetch := fetchMove(t, misty.InstanceID)
	fetch.Cost = &legal.MoveCost{Life: 1}
	return input(0, v, passMove(0), castMove(t, 0, bear.InstanceID, "Cast Hill Giant"), fetch)
}

// sixDrop is a 6/6 for {5}{R}: one mana more than the five Mountains.
func sixDrop() protocol.CardView {
	c := creature(cardID(21), 0, "Six Drop", 6, 6)
	c.TypeLine, c.ManaCost = "Creature — Giant", "{5}{R}"
	return c
}

func TestFetchIsCrackedBeforeTheCasts(t *testing.T) {
	in := fetchAndCast(t, 1)
	off := withConfig(func(c *heuristic.Config) { c.FetchBeforeCasts = false })
	if got := chose(t, in, decide(t, off, in)); got != "Cast Hill Giant" {
		t.Fatalf("back-out chose %q; want it to reproduce the cast before the fetch", got)
	}
	d := decide(t, heuristic.New(), in)
	if in.Moves[d.Index].Kind != legal.KindActivate {
		t.Errorf("chose %q (%s); want the fetch cracked first", chose(t, in, d), d.Reason)
	}
}

// A fetch whose land enters tapped (Evolving Wilds) adds no mana this
// turn, so the cast keeps its place.
func TestFetchFirstNeedsAnUntappedLand(t *testing.T) {
	in := fetchAndCast(t, 0)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Hill Giant" {
		t.Errorf("chose %q; want the cast, the fetched land enters tapped", got)
	}
}

// With every card in hand already on offer the land's mana unlocks
// nothing, so the cast keeps its place.
func TestFetchFirstNeedsACardTheManaMightUnlock(t *testing.T) {
	in := fetchAndCast(t, 1)
	in.View.Seats[0].Hand.Cards = in.View.Seats[0].Hand.Cards[:1]
	in.View.Seats[0].Hand.Count = 1
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Hill Giant" {
		t.Errorf("chose %q; want the cast, nothing in hand waits on the mana", got)
	}
}

// A landfall payoff on offer is cast before the fetch, which then sets it
// off.
func TestFetchWaitsForALandfallPayoff(t *testing.T) {
	cobra := creature(cardID(22), 0, "Landfall Cobra", 2, 1)
	cobra.TypeLine, cobra.ManaCost = "Creature — Snake", "{1}{G}"
	cobra.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Landfall — add one mana",
		Purpose: &protocol.PurposeView{LandfallPayoff: &protocol.LandfallPayoffView{Mana: 1}}}}
	in := fetchAndCast(t, 1, cobra)
	in.Moves = append(in.Moves, castMove(t, 0, cobra.InstanceID, "Cast Landfall Cobra"))
	d := decide(t, heuristic.New(), in)
	if in.Moves[d.Index].Kind == legal.KindActivate {
		t.Errorf("chose %q (%s); want a cast before the fetch, a landfall payoff is on offer", chose(t, in, d), d.Reason)
	}
}
