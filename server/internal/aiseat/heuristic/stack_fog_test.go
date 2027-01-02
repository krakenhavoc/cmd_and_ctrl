package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// stack_fog_test.go pins #9987's last item (Config.FogReadsStackDamage):
// look24's Aurelia window (stack_pain_test.go) with a fog of all damage in
// place of Teferi's Protection. The bot on 4 life, Aurelia's 3 to each
// opponent on the stack and seven creatures attacking it: Comeuppance
// ("prevent all damage that would be dealt to you and planeswalkers you
// control this turn by sources you don't control") cast now is the line
// that lives.

// aureliaFogWindow is aureliaWindow with the shield in hand replaced by
// name, at cost, declaring pv. The City of Brass doesn't hurt, so only the
// shield's price is read.
func aureliaFogWindow(t *testing.T, name, cost string, pv protocol.PurposeView) aiseat.Input {
	t.Helper()
	in := aureliaWindow(t, 4, false)
	hand := in.View.Seats[0].Hand.Cards
	for i := range hand {
		if hand[i].Name == "Teferi's Protection" {
			hand[i].Name, hand[i].ManaCost, hand[i].Purpose = name, cost, &pv
		}
	}
	in.Moves[2].Label = name
	return in
}

func comeuppance() protocol.PurposeView {
	return protocol.PurposeView{Answers: &[]string{"prevent", "remove"}, ShieldsController: true}
}

func TestAllDamageFogStopsTheStacksDamage(t *testing.T) {
	in := aureliaFogWindow(t, "Comeuppance", "{3}{W}", comeuppance())
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Comeuppance" {
		logRank(t, heuristic.New(), in)
		t.Errorf("chose %q, want Comeuppance: Aurelia's 3 and the attack kill the bot before blockers", got)
	}
	off := withConfig(func(c *heuristic.Config) { c.FogReadsStackDamage = false })
	if got := chose(t, in, decide(t, off, in)); got == "Comeuppance" {
		t.Errorf("with FogReadsStackDamage off still cast Comeuppance; the test no longer shows its price")
	}
}

// Guards: a combat-bound fog (Take the Bait's combat_grant, Holy Day's
// combat-only prevention) doesn't stop Aurelia's trigger, so it keeps the
// old reading; and with the stack's damage short of lethal, Comeuppance
// is worth nothing yet.
func TestAllDamageFogGuards(t *testing.T) {
	for _, tc := range []struct {
		name, cost string
		pv         protocol.PurposeView
	}{
		{"Take the Bait", "{2}{W}", protocol.PurposeView{Answers: &[]string{"prevent", "combat_grant"}, ShieldsController: true}},
		{"Holy Day", "{W}", protocol.PurposeView{Answers: &[]string{"prevent"}, PreventsCombatDamageOnly: true}},
	} {
		in := aureliaFogWindow(t, tc.name, tc.cost, tc.pv)
		on := rankValue(t, heuristic.New(), in, tc.name)
		off := rankValue(t, withConfig(func(c *heuristic.Config) { c.FogReadsStackDamage = false }), in, tc.name)
		if on != off {
			t.Errorf("%s: %.3f with FogReadsStackDamage, %.3f without; want the same", tc.name, on, off)
		}
	}
	in := aureliaFogWindow(t, "Comeuppance", "{3}{W}", comeuppance())
	in.View.Seats[0].Life = 40
	on := rankValue(t, heuristic.New(), in, "Comeuppance")
	off := rankValue(t, withConfig(func(c *heuristic.Config) { c.FogReadsStackDamage = false }), in, "Comeuppance")
	if on != off {
		t.Errorf("on 40 life: Comeuppance at %.3f with FogReadsStackDamage, %.3f without; want the same", on, off)
	}
}
