package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ramp_first_round_one_test.go is #8049: bot82's seed 8203004, round 1,
// cut down. Command Tower is tapped for the Sol Ring on the battlefield,
// whose {C}{C} is open; Mind Stone and a 2/2 flier for two (the Ballista for X=1 priced +1.28) are on offer, with
// a seven-drop in hand.
func TestTurnOneSolRingCastsTheRockBeforeASmallCreature(t *testing.T) {
	tower := basicOf(cardID(100), "Command Tower", "{W|U|B|R|G}")
	tower.Tapped = true
	ring := rockCard(cardID(101), "Sol Ring", "{1}", "{C}{C}")
	stone := rockCard(cardID(20), "Mind Stone", "{2}", "{C}")
	ballista := creature(cardID(21), 0, "Ballista", 2, 2, func(c *protocol.CardView) { c.ManaCost = "{2}"; c.Abilities = []string{"flying"} })
	marauders := bigSpell(cardID(40))
	marauders.ManaCost = "{5}{R}{R}"
	v := newView([]protocol.PlayerView{newSeat(0, withHand(stone, ballista, marauders)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(tower, ring), withTurn(1, 0, "precombat_main"))
	in := input(0, v, passMove(0),
		castMove(t, 0, ballista.InstanceID, "Cast Ballista"),
		castMove(t, 0, stone.InstanceID, "Cast Mind Stone"))

	d := decide(t, heuristic.New(), in)
	t.Logf("chose %q (%s)", chose(t, in, d), d.Reason)
	if got := chose(t, in, d); got != "Cast Mind Stone" {
		t.Errorf("chose %q (%s), want Cast Mind Stone", got, d.Reason)
	}
	off := heuristic.DefaultConfig()
	off.RampFirstRoundOne = false
	d = decide(t, heuristic.NewWithConfig(off), in)
	t.Logf("switch off: chose %q (%s)", chose(t, in, d), d.Reason)
	if got := chose(t, in, d); got != "Cast Ballista" {
		t.Errorf("switch off: chose %q; the test no longer shows #8049", got)
	}
	// Round 2 is the owner's rule already, with the switch on or off.
	in.View.Turn.Number, in.View.Turn.Seq = 2, 2
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "Cast Mind Stone" {
		t.Errorf("round 2, switch off: chose %q, want Cast Mind Stone (#6655)", got)
	}
}
