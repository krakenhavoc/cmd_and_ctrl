package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// rock_tie_colours_test.go is #8048: two rocks of one price are on offer
// on turn 2, and the one making the colours the hand asks for is cast,
// whatever the move order.

func tieTalisman(id, name, colours string) protocol.CardView {
	c := rockCard(id, name, "{2}", "{C}")
	c.ManaAbilities = append(c.ManaAbilities, protocol.ManaAbilityView{Index: 1, TapCost: true, Produced: colours})
	return c
}

// rockTieTable is bot82's seed 8202001 round 2, cut down: otc-quick-draw
// on Mountain and Island, a colourless rock offered before a Talisman,
// and a hand of red and blue cards. `lands` are the bot's untapped lands.
func rockTieTable(t *testing.T, plain, coloured protocol.CardView, lands ...protocol.CardView) aiseat.Input {
	t.Helper()
	marauders := bigSpell(cardID(40))
	marauders.ManaCost = "{5}{R}{R}"
	idea := spell(cardID(41), 0, "Radical Idea", "{1}{U}")
	hand := []protocol.CardView{plain, coloured, marauders, idea}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(lands...), withTurn(2, 0, "precombat_main"))
	return input(0, v, passMove(0),
		castMove(t, 0, plain.InstanceID, "Cast "+plain.Name),
		castMove(t, 0, coloured.InstanceID, "Cast "+coloured.Name))
}

func TestRockTieGoesToTheColoursTheHandNeeds(t *testing.T) {
	off := heuristic.DefaultConfig()
	off.RockTieColours = false
	cases := []struct {
		name            string
		plain, coloured protocol.CardView
		lands           []protocol.CardView
	}{
		{
			// Seed 8202001: {C} or a {U}/{R} the lands already make.
			name:     "Talisman of Creativity over a colourless rock",
			plain:    rockCard(cardID(20), "Mind Stone", "{2}", "{C}"),
			coloured: tieTalisman(cardID(21), "Talisman of Creativity", "{U|R}"),
			lands:    []protocol.CardView{basicOf(cardID(100), "Mountain", "{R}"), basicOf(cardID(101), "Island", "{U}")},
		},
		{
			// Seed 8201003's shape: the Talisman makes the missing colour,
			// the other one only a colour already there.
			name:     "Talisman of Curiosity's blue over Talisman of Impulse's red",
			plain:    tieTalisman(cardID(20), "Talisman of Impulse", "{R|G}"),
			coloured: tieTalisman(cardID(21), "Talisman of Curiosity", "{G|U}"),
			lands:    []protocol.CardView{basicOf(cardID(100), "Mountain", "{R}"), basicOf(cardID(101), "Forest", "{G}")},
		},
	}
	for _, tc := range cases {
		in := rockTieTable(t, tc.plain, tc.coloured, tc.lands...)
		want := "Cast " + tc.coloured.Name
		d := decide(t, heuristic.New(), in)
		t.Logf("%s: chose %q (%s)", tc.name, chose(t, in, d), d.Reason)
		if got := chose(t, in, d); got != want {
			t.Errorf("%s: chose %q (%s), want %q", tc.name, got, d.Reason, want)
		}
		d = decide(t, heuristic.NewWithConfig(off), in)
		t.Logf("%s, switch off: chose %q (%s)", tc.name, chose(t, in, d), d.Reason)
		if got := chose(t, in, d); got == want {
			t.Errorf("%s, switch off: chose %q; the test no longer shows #8048", tc.name, got)
		}
	}
}
