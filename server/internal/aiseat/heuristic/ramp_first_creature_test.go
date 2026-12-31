package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ramp_first_creature_test.go is #10347: bot386's seed 38610002, round
// 2, seq 152, cut down. Two Forests are open; Sakura-Tribe Elder (+0.47)
// and a 1/1 for two (Walking Ballista for X=1, +1.28 at the table) are on
// offer, with Apex Devastator in hand. Ramp first takes the Elder, whose
// row sacrifices it for a basic land; with the switch off the bot casts
// the 1/1, as it did at the table.
func TestTurnTwoCastsSakuraTribeElderBeforeASmallCreature(t *testing.T) {
	f1 := basicOf(cardID(100), "Forest", "{G}")
	f2 := basicOf(cardID(101), "Forest", "{G}")
	elder := creature(cardID(20), 0, "Sakura-Tribe Elder", 1, 1, func(c *protocol.CardView) {
		c.ManaCost = "{1}{G}"
		c.AbilityRows = []protocol.AbilityRowView{{
			Kind:          "activated",
			Label:         "Sacrifice Sakura-Tribe Elder: Search your library for a basic land card, put it onto the battlefield tapped, then shuffle.",
			Purpose:       &protocol.PurposeView{Lands: 1},
			SacrificeSelf: true,
		}}
	})
	ballista := creature(cardID(21), 0, "Ballista", 1, 1, func(c *protocol.CardView) { c.ManaCost = "{2}"; c.Abilities = []string{"flying"} })
	devastator := bigSpell(cardID(40))
	devastator.ManaCost = "{8}{G}{G}"
	v := newView([]protocol.PlayerView{newSeat(0, withHand(elder, ballista, devastator)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(f1, f2), withTurn(2, 0, "precombat_main"))
	in := input(0, v, passMove(0),
		castMove(t, 0, ballista.InstanceID, "Cast Ballista"),
		castMove(t, 0, elder.InstanceID, "Cast Sakura-Tribe Elder"))

	d := decide(t, heuristic.New(), in)
	t.Logf("chose %q (%s)", chose(t, in, d), d.Reason)
	if got := chose(t, in, d); got != "Cast Sakura-Tribe Elder" {
		t.Errorf("chose %q (%s), want Cast Sakura-Tribe Elder", got, d.Reason)
	}
	off := heuristic.DefaultConfig()
	off.RampFirstLandCreature = false
	d = decide(t, heuristic.NewWithConfig(off), in)
	t.Logf("switch off: chose %q (%s)", chose(t, in, d), d.Reason)
	if got := chose(t, in, d); got != "Cast Ballista" {
		t.Errorf("switch off: chose %q; the test no longer shows #10347", got)
	}
	// Round 4 is past ramp first: the price decides, as before.
	in.View.Turn.Number, in.View.Turn.Seq = 4, 4
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Ballista" {
		t.Errorf("round 4: chose %q; the rule reaches past turn 3", got)
	}
}
