package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counter_commander_tax_test.go pins Config.CounterCommanderAtTax
// (#9128): a counter at an opposing commander spell is priced as removal
// prices the landed commander, capped at its tax and one turn.

var counterCommanderAtTax = func(c *heuristic.Config) { c.CounterCommanderAtTax = true }

func opposingCommanderSpell(name string, p, t int, cost string, opts ...func(*protocol.CardView)) protocol.CardView {
	c := spell(cardID(30), 1, name, cost)
	c.TypeLine = "Legendary Creature"
	c.Power, c.Toughness = p, t
	c.IsCommander = true
	for _, o := range opts {
		o(&c)
	}
	return c
}

func TestACounterAtACommanderSpellIsPricedAtItsTax(t *testing.T) {
	const counter, keep = "Counter it", "Pass priority"
	// A vanilla 5/5 commander for five: its body clears the keep bar at
	// full hands, its tax-and-one-hit price does not.
	big := opposingCommanderSpell("Big Commander", 5, 5, "{3}{G}{G}")
	in := threatTable(t, big, nil)
	checkPick(t, in, heuristic.New(), counter)
	checkPick(t, in, withConfig(counterCommanderAtTax), keep)

	// The same body that is not a commander is still countered.
	plain := big
	plain.IsCommander = false
	checkPick(t, threatTable(t, plain, nil), withConfig(counterCommanderAtTax), counter)
}
