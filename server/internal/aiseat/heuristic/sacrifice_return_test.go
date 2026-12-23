package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sacrifice_return_test.go is data50's Config.SacrificeReturnsTarget
// (sacrifice_return.go): Spirit-Sister's Call's "you may sacrifice a
// permanent that shares a card type with the chosen card; if you do,
// return the chosen card" is priced at the card it returns.

func sisterReturnFree() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.SacrificeReturnsTarget = false
	return heuristic.NewWithConfig(c)
}

// sistersCall is the enchantment, declaring its return payoff, and its
// resolving end-step trigger targeting graveyard card `target`.
func sistersCall(id, target string) (protocol.CardView, protocol.StackItemView) {
	c := protocol.CardView{
		InstanceID: id, Name: "Spirit-Sister's Call",
		Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Enchantment", ManaCost: "{3}{W}{B}", KnownByYou: true,
	}
	withSacrificePayoff("Spirit-Sister's Call — choose a permanent card in your graveyard; you may sacrifice a permanent sharing a card type with it to return it",
		protocol.SacrificePayoffView{ReturnsTarget: true})(&c)
	return c, protocol.StackItemView{
		ID: "item-" + id, Kind: "triggered", Controller: seatID(0).String(), Owner: seatID(0).String(),
		SourceCardID: id, Targets: []protocol.TargetRefView{{Kind: "card", ID: target}},
	}
}

// data50 all-heuristic seed 7510520 (dsc-miracle-worker beside
// mono-blue-artifacts, gruul-counters and selesnya-tokens), turn 7 end
// step: the trigger targets Ondu Spiritdancer (a 3/3 for five) and a 2/2
// Horror token is on offer. Develop chose nothing, as it did on every
// one of the game's 8 prompts.
func TestSpiritSistersCallTradesATokenForItsTarget(t *testing.T) {
	ondu := graveyardCardView(cardID(9), 0, "Ondu Spiritdancer", "Creature — Kor Cleric", "{4}{W}", func(c *protocol.CardView) { c.Power, c.Toughness = 3, 3 })
	call, item := sistersCall(cardID(1), ondu.InstanceID)
	aminatou := creature(cardID(2), 0, "Aminatou, Veil Piercer", 2, 4, func(c *protocol.CardView) { c.IsCommander = true; c.ManaCost = "{1}{W}{U}{B}" })
	investigators := creature(cardID(3), 0, "Phenomenon Investigators", 3, 4, func(c *protocol.CardView) { c.ManaCost = "{2}{U}{B}" })
	horror := creature(cardID(4), 0, "Horror", 2, 2, tokenOpt, func(c *protocol.CardView) { c.SummoningSick = true })
	opp := creature(cardID(5), 1, "Grizzly Bears", 2, 2)
	v := newView([]protocol.PlayerView{newSeat(0, withGraveyard(ondu)), newSeat(1)},
		withBattlefield(call, aminatou, investigators, horror, opp),
		withStackItems(item),
		withTurn(7, 0, "end"))
	in := sacrificePrompt(t, v, call, aminatou, investigators, horror)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "choose Horror" {
		t.Errorf("the heuristic chose %q, want the Horror token for Ondu Spiritdancer", got)
	}
	if got := chose(t, in, decide(t, sisterReturnFree(), in)); got != "choose nothing" {
		t.Errorf("with SacrificeReturnsTarget off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// The return is not worth the commander: with only Aminatou to give up
// for a 1/1, the bot keeps her.
func TestSpiritSistersCallKeepsItsCommanderForASmallTarget(t *testing.T) {
	elf := graveyardCardView(cardID(9), 0, "Llanowar Elves", "Creature — Elf Druid", "{G}", func(c *protocol.CardView) { c.Power, c.Toughness = 1, 1 })
	call, item := sistersCall(cardID(1), elf.InstanceID)
	aminatou := creature(cardID(2), 0, "Aminatou, Veil Piercer", 2, 4, func(c *protocol.CardView) { c.IsCommander = true; c.ManaCost = "{1}{W}{U}{B}" })
	v := newView([]protocol.PlayerView{newSeat(0, withGraveyard(elf)), newSeat(1)},
		withBattlefield(call, aminatou),
		withStackItems(item),
		withTurn(7, 0, "end"))
	in := sacrificePrompt(t, v, call, aminatou)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "choose nothing" {
		t.Errorf("the heuristic chose %q, want to keep its commander over a 1/1", got)
	}
}

// With no trigger on the stack naming a target, the payoff is unknown
// and nothing is sacrificed.
func TestSpiritSistersCallWithoutItsTargetSacrificesNothing(t *testing.T) {
	call, _ := sistersCall(cardID(1), cardID(9))
	horror := creature(cardID(4), 0, "Horror", 2, 2, tokenOpt)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(call, horror),
		withTurn(7, 0, "end"))
	in := sacrificePrompt(t, v, call, horror)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "choose nothing" {
		t.Errorf("the heuristic chose %q with no target to return", got)
	}
}
