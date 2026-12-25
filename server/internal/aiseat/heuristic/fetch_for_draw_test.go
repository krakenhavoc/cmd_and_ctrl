package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// fetch_for_draw_test.go — #7150: a fetch cracked in the end step before
// the bot's turn for the draw its land pays for. judged-bf0ae8c7-1323-s3 is
// the judged window.

// fetchForDrawCase7150 is seat 0 at the last end step before its turn with Misty
// Rainforest, `lands` untapped lands and Fact or Fiction, not on offer.
type fetchForDrawCase7150 struct {
	lands, painful int
	life, power    int
	active         int
	entersTapped   bool
	cost           string
	more           []protocol.CardView
	offer          []protocol.CardView
	board          []protocol.CardView
}

func (c fetchForDrawCase7150) input(t *testing.T) aiseat.Input {
	t.Helper()
	misty := fetchLand(cardID(1), 1)
	misty.ActivatedAbilities[0].LifeCost = 1
	if !c.entersTapped {
		misty.ActivatedAbilities[0].Purpose.LandsUntapped = 1
	}
	fof := factOrFiction(cardID(20))
	if c.cost != "" {
		fof.ManaCost = c.cost
	}
	hand := append(append([]protocol.CardView{fof}, c.more...), c.offer...)
	lands := manaLands(c.lands, 0, 100)
	for i := range c.painful {
		lands[i].ManaAbilities[0].LifeCost = 1
	}
	bf := append(append([]protocol.CardView{misty}, lands...), c.board...)
	if c.power > 0 {
		bf = append(bf, creature(cardID(60), 1, "Attacker", c.power, 4))
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(c.life), withHand(hand...)), newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4))},
		withBattlefield(bf...), withTurn(9, c.active, "end"),
	)
	v.Turn.PriorityHolder = 0
	fetch := fetchMove(t, misty.InstanceID)
	fetch.Cost = &legal.MoveCost{Life: 1}
	in := input(0, v, passMove(0), fetch)
	for _, o := range c.offer {
		in.Moves = append(in.Moves, castMove(t, 0, o.InstanceID, "Cast "+o.Name))
	}
	return in
}

func TestFetchIsCrackedForTheEndStepsDraw(t *testing.T) {
	// #8239's FetchCountsItsLand cracks the fetch for its own land at
	// this life (fetch_own_land_test.go); off here, these windows are the
	// draw's alone.
	draw := withConfig(func(c *heuristic.Config) { c.FetchCountsItsLand = false })
	off := withConfig(func(c *heuristic.Config) { c.FetchForEndStepDraw, c.FetchCountsItsLand = false, false })
	cracks := func(p *heuristic.Policy, c fetchForDrawCase7150) (bool, string) {
		in := c.input(t)
		d := decide(t, p, in)
		return d.Index >= 0 && in.Moves[d.Index].Kind == legal.KindActivate, d.Reason
	}
	// 12 life facing 9 power: the 1 life is dear at the life the attack
	// leaves, so the crack alone is not worth it.
	window := fetchForDrawCase7150{lands: 3, life: 12, power: 9, active: 3}
	if got, why := cracks(off, window); got {
		t.Fatalf("switch off: the fetch is cracked (%s); the test shows nothing", why)
	}
	if got, why := cracks(draw, window); !got || !strings.Contains(why, "Fact or Fiction") {
		t.Fatalf("the fetch is not cracked for Fact or Fiction (%s)", why)
	}

	landfall := creature(cardID(30), 0, "Tatyova, Benthic Druid", 3, 3)
	landfall.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Purpose: &protocol.PurposeView{LandfallPayoff: &protocol.LandfallPayoffView{Draws: 1}}}}
	abolisher := creature(cardID(61), 3, "Grand Abolisher", 2, 2)
	abolisher.AbilityRows = []protocol.AbilityRowView{{Kind: "static", LocksOpponentsOnYourTurn: true}}
	for _, tc := range []struct {
		name string
		edit func(*fetchForDrawCase7150)
	}{
		{"the land enters tapped", func(c *fetchForDrawCase7150) { c.entersTapped = true }},
		{"still a mana short", func(c *fetchForDrawCase7150) { c.lands = 2 }},
		{"a colour neither the lands nor the fetch make", func(c *fetchForDrawCase7150) { c.cost = "{3}{W}" }},
		{"two blue, and the fetch finds one land", func(c *fetchForDrawCase7150) { c.cost = "{2}{U}{U}" }},
		{"the painful lands leave it in reach", func(c *fetchForDrawCase7150) { c.painful = 2 }},
		{"the fetch's life alone leaves it in reach", func(c *fetchForDrawCase7150) { c.life = 10 }},
		{"a landfall payoff in hand wants it", func(c *fetchForDrawCase7150) { c.more = []protocol.CardView{landfall} }},
		{"it can't cast on this turn", func(c *fetchForDrawCase7150) { c.board = []protocol.CardView{abolisher} }},
		{"an earlier opponent's end step", func(c *fetchForDrawCase7150) { c.active = 1 }},
	} {
		c := window
		tc.edit(&c)
		if got, why := cracks(draw, c); got {
			t.Errorf("%s: the fetch is cracked (%s)", tc.name, why)
		}
	}
	// With painless lands enough for the draw itself, the draw is cast and
	// the fetch is no part of it.
	c := window
	c.lands = 4
	c.cost = "{3}{R}"
	in := c.input(t)
	in.Moves = append(in.Moves, castMove(t, 0, cardID(20), "Cast Fact or Fiction"))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Fact or Fiction" {
		t.Errorf("with four lands: chose %q, want the draw", got)
	}
}
