package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// chalice_counters_test.go is Config.ReadsManaValueCounters (#9047): which
// casts a Chalice of the Void counters.

func blindToChalice() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.ReadsManaValueCounters = false })
}

func chalice(id string, seat, counters int) protocol.CardView {
	c := creature(id, seat, "Chalice of the Void", 0, 0)
	c.TypeLine, c.ManaCost = "Artifact", "{X}{X}"
	c.Counters = map[string]int{"charge": counters}
	c.Purpose = &protocol.PurposeView{EntryCounters: &[]protocol.EntryCounterView{{Kind: "charge", AmountIsX: true}}}
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Counter that spell",
		Purpose: &protocol.PurposeView{CountersManaValue: "source_charge_counters"}}}
	return c
}

// underChalice is the bot's main phase with one creature to cast.
func underChalice(t *testing.T, spell protocol.CardView, params map[string]any, theirs ...protocol.CardView) aiseat.Input {
	t.Helper()
	m := withMana(castMove(t, 0, spell.InstanceID, "cast"), "{3}")
	for k, v := range params {
		m = withParam(t, m, k, v)
	}
	return handTable(spell, theirs, m, onStep("precombat_main"))
}

func TestWhichCastsAChaliceCounters(t *testing.T) {
	bear := func(edit func(*protocol.CardView)) protocol.CardView {
		c := creature(cardID(20), 0, "Bear", 4, 4)
		c.ManaCost = "{1}{G}"
		if edit != nil {
			edit(&c)
		}
		return c
	}
	x := bear(func(c *protocol.CardView) { c.ManaCost = "{X}{G}" })
	sure := bear(func(c *protocol.CardView) { c.CantBeCountered = true })
	for _, tc := range []struct {
		name     string
		spell    protocol.CardView
		params   map[string]any
		seat, on int
		want     bool
	}{
		{"the bot's own Chalice", bear(nil), nil, 0, 2, true},
		{"an opponent's Chalice", bear(nil), nil, 1, 2, true},
		{"another mana value", bear(nil), nil, 0, 1, false},
		{"X counts as announced", x, map[string]any{"x_value": 1}, 1, 2, true},
		{"another X", x, map[string]any{"x_value": 2}, 1, 2, false},
		{"can't be countered", sure, nil, 1, 2, false},
		{"face down at 0", bear(nil), map[string]any{"alternative_cost": "morph"}, 1, 0, true},
		{"face down is not its printed cost", bear(nil), map[string]any{"alternative_cost": "morph"}, 1, 2, false},
	} {
		in := underChalice(t, tc.spell, tc.params, chalice(cardID(30), tc.seat, tc.on))
		if got := chose(t, in, decide(t, blindToChalice(), in)); got != "cast" {
			t.Errorf("%s: with the switch off chose %q; the test shows no difference", tc.name, got)
		}
		if got := chose(t, in, decide(t, heuristic.New(), in)); (got == passIt) != tc.want {
			t.Errorf("%s: chose %q, countered: %v", tc.name, got, tc.want)
		}
	}
}

// A commander's tax is no part of its mana value.
func TestAChaliceReadsACommandersPrintedCost(t *testing.T) {
	cmdr := creature(cardID(20), 0, "Commander", 4, 4)
	cmdr.ManaCost, cmdr.IsCommander = "{1}{G}", true
	at := func(counters int) string {
		in := handTable(protocol.CardView{}, []protocol.CardView{chalice(cardID(30), 1, counters)},
			withParam(t, withMana(castMove(t, 0, cmdr.InstanceID, "cast"), "{3}{G}"), "from_zone", "command"), onStep("precombat_main"))
		s := &in.View.Seats[0]
		s.Hand.Cards, s.Command.Cards = nil, []protocol.CardView{cmdr}
		return chose(t, in, decide(t, heuristic.New(), in))
	}
	if got := at(2); got != passIt {
		t.Errorf("under a Chalice on 2 chose %q for a two-mana commander", got)
	}
	if got := at(4); got != "cast" {
		t.Errorf("under a Chalice on 4 chose %q; the tax is not mana value", got)
	}
}

// The X charges a card for each card of the bot's own it shuts off.
func TestAChalicesXChargesItsOwnCards(t *testing.T) {
	one := func(n int, edit func(*protocol.CardView)) protocol.CardView {
		c := creature(cardID(n), 0, "One-drop", 1, 1)
		c.ManaCost = "{G}"
		if edit != nil {
			edit(&c)
		}
		return c
	}
	charge := func(hand, command []protocol.CardView) float64 {
		ch := chalice(cardID(20), 0, 0)
		in := underChalice(t, ch, map[string]any{"x_value": 1})
		s := &in.View.Seats[0]
		s.Hand.Cards = append(s.Hand.Cards, hand...)
		s.Command.Cards = append(s.Command.Cards, command...)
		return valueOfMove(t, blindToChalice(), in, 1) - valueOfMove(t, heuristic.New(), in, 1)
	}
	hand := heuristic.DefaultConfig().Weights.Hand
	near := func(a, b float64) bool { return a-b < 1e-6 && b-a < 1e-6 }
	for _, tc := range []struct {
		name          string
		hand, command []protocol.CardView
		want          float64
	}{
		{"no cards", nil, nil, 0},
		{"one in hand", []protocol.CardView{one(21, nil)}, nil, hand},
		{"one in hand and the commander", []protocol.CardView{one(21, nil)}, []protocol.CardView{one(22, nil)}, 2 * hand},
		{"a two-drop", []protocol.CardView{one(21, func(c *protocol.CardView) { c.ManaCost = "{1}{G}" })}, nil, 0},
		{"an X spell", []protocol.CardView{one(21, func(c *protocol.CardView) { c.ManaCost = "{X}{G}" })}, nil, 0},
		{"one that can't be countered", []protocol.CardView{one(21, func(c *protocol.CardView) { c.CantBeCountered = true })}, nil, 0},
	} {
		if got := charge(tc.hand, tc.command); !near(got, tc.want) {
			t.Errorf("%s: charged %.2f, want %.2f", tc.name, got, tc.want)
		}
	}
}
