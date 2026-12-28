package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counter_forgone_gift_test.go is Config.CounterNetsRemovalGift (#9102,
// bot253): a counter at removal aimed at the bot's permanent saves the
// permanent less the token the removal would give the bot.

func withoutCounterNetsRemovalGift() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.CounterNetsRemovalGift = false
	return heuristic.NewWithConfig(c)
}

// opposingPongify is an opponent's Pongify, declared as the catalog declares it:
// remove, and its target's controller gets a 3/3 Ape.
func opposingPongify() protocol.CardView {
	p := spell(cardID(30), 1, "Pongify", "{U}")
	p.Purpose = &protocol.PurposeView{
		Answers: &[]string{"remove"},
		Targets: &[]protocol.TargetPurposeView{{Slot: 0, Returns: &protocol.TargetReturnView{CreatureTokens: 1, TokenPower: 3, TokenToughness: 3}}},
	}
	return p
}

// bot253's 009fdf88 turn 10 in small: Pongify at the bot's Baleful Strix,
// Counterspell in hand. The Ape is worth more than the 1/1 it replaces.
func TestCounterKeptOffPongifyAtASmallCreature9102(t *testing.T) {
	counter := spell(cardID(1), 0, "Counterspell", "{U}{U}")
	strix := creature(cardID(10), 0, "Baleful Strix", 1, 1, keywords("flying", "deathtouch"))
	strix.TypeLine = "Artifact Creature — Bird"
	strix.ManaCost = "{U}{B}"
	in := paybackTable(t, counter, opposingPongify(), []protocol.TargetRefView{{Kind: "card", ID: strix.InstanceID}}, 26, 1, strix)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want to take the Ape and keep Counterspell", got)
	}
	if got := chose(t, in, decide(t, withoutCounterNetsRemovalGift(), in)); got != "Counter it" {
		t.Errorf("with CounterNetsRemovalGift off the heuristic chose %q; the test no longer shows #9102", got)
	}
}

// The gift is taken off the save, not instead of it: Pongify at a 7/7 is
// still countered.
func TestCounterStillAtPongifyAtABigCreature9102(t *testing.T) {
	counter := spell(cardID(1), 0, "Counterspell", "{U}{U}")
	big := creature(cardID(10), 0, "Big Wurm", 7, 7, keywords("trample"))
	big.ManaCost = "{5}{G}{G}"
	in := paybackTable(t, counter, opposingPongify(), []protocol.TargetRefView{{Kind: "card", ID: big.InstanceID}}, 26, 1, big)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Counter it" {
		t.Errorf("the heuristic chose %q, want Counterspell to keep the 7/7", got)
	}
}
