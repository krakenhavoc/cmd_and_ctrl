package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// idle_pump_test.go is #3615's Config.PriceIdlePumps: a self pump that
// only adds toughness, with nothing for the toughness to stop.

// gargoyle is Basalt Gargoyle as the catalog declares its row: "{R}: This
// creature gets +0/+1 until end of turn.", the `pump` answer.
func gargoyle(opts ...cardOpt) protocol.CardView {
	c := creature(cardID(1), 0, "Basalt Gargoyle", 3, 2, opts...)
	answers := []string{"pump"}
	c.ActivatedAbilities = append(c.ActivatedAbilities, protocol.ActivatedAbilityView{
		Index: 0, Label: "{R}: This creature gets +0/+1 until end of turn.", ManaCost: "{R}",
		Purpose: &protocol.PurposeView{Answers: &answers, Pump: &protocol.PumpView{Toughness: 1}},
	})
	return c
}

func noIdlePumps() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceIdlePumps = false
	return heuristic.NewWithConfig(c)
}

const pumpLabel = "Basalt Gargoyle: {R}: This creature gets +0/+1 until end of turn."

// The arena's case: the bot's own postcombat main phase, an empty stack,
// spare red. The pump stops nothing; the bot keeps the mana. With the
// price off it is ActivateBase less its mana, the price that, with the
// mana sink's spare-mana bar, sent it in every turn in the baseline.
func TestNoToughnessPumpAfterCombatWithNothingToStop(t *testing.T) {
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(append([]protocol.CardView{gargoyle()}, manaLands(2, 0, 100)...)...),
		withTurn(7, 0, "postcombat_main"))
	in := input(0, v, passMove(0), activate(t, 0, cardID(1), pumpLabel, nil))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want to keep its mana", got)
	}
	on, off := rankValue(t, heuristic.New(), in, pumpLabel), rankValue(t, noIdlePumps(), in, pumpLabel)
	if !(on < 0 && off > on) {
		t.Errorf("the idle pump priced %.2f, and %.2f with PriceIdlePumps off; want it below passing and below the old price", on, off)
	}
}

// What the held mana is for: a Bolt at the Gargoyle is answered by the
// pump, priced as the save it is.
func TestToughnessPumpStillAnswersABolt(t *testing.T) {
	c, it := bolt(1, cardID(9), cardID(1), 3)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(append([]protocol.CardView{gargoyle()}, manaLands(2, 0, 100)...)...),
		withStack(c), withStackItems(it), withTurn(7, 1, "postcombat_main"))
	in := input(0, v, passMove(0), activate(t, 0, cardID(1), pumpLabel, nil))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != pumpLabel {
		t.Errorf("the heuristic chose %q, want the pump that saves the Gargoyle", got)
	}
}

// In combat with damage to come the toughness can matter, so the pump
// keeps the price it had.
func TestToughnessPumpKeepsItsPriceInCombat(t *testing.T) {
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(append([]protocol.CardView{gargoyle(blocking(cardID(5))), creature(cardID(5), 1, "Ogre", 3, 3, attacking(0))}, manaLands(2, 0, 100)...)...),
		withTurn(7, 1, "declare_blockers"))
	in := input(0, v, passMove(0), activate(t, 0, cardID(1), pumpLabel, nil))
	on := rankValue(t, heuristic.New(), in, pumpLabel)
	off := rankValue(t, noIdlePumps(), in, pumpLabel)
	if !nearly(on, off) {
		t.Errorf("a blocking Gargoyle's pump priced %.3f, want the unchanged %.3f", on, off)
	}
}
