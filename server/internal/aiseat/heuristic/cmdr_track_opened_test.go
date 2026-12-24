package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cmdr_track_opened_test.go — #7715: held removal at the one creature able
// to block the bot's commander is cast when it opens that commander's hit
// on the commander-damage track.

func noCommanderTrack() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.OpensCommanderTrack = false
	return heuristic.NewWithConfig(c)
}

// trackTable is judged-d94f784c-1389-s0 in small: the bot holds a
// Mortify-like instant, its flying commander of the given power has hit
// nobody yet, and seat 1 on 38 has one 4/4 flying commander of its own to
// block it with. opts change the view.
func trackTable(t *testing.T, power int, opts ...func(*protocol.GameView)) (aiseat.Input, string) {
	t.Helper()
	valgavoth := creature(cardID(5), 0, "Valgavoth, Harrower of Souls", power, power, keywords("flying"))
	valgavoth.IsCommander = true
	aurelia := creature(cardID(1), 1, "Aurelia, the Law Above", 4, 4, keywords("flying", "vigilance"))
	aurelia.IsCommander = true
	mine := cardID(20)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(myMortify(mine))), newSeat(1, withLife(38)), newSeat(2, withLife(38))},
		withBattlefield(append([]protocol.CardView{valgavoth, aurelia}, manaLands(3, 0, 100)...)...),
		withTurn(9, 0, "precombat_main"),
	)
	v.Turn.PriorityHolder = 0
	for _, o := range opts {
		o(&v)
	}
	const label = "Mortify Aurelia"
	return input(0, v, passMove(0), castMove(t, 0, mine, label, cardTarget(aurelia.InstanceID))), label
}

// A 14/14 that has 21 to go: Aurelia is not worth throwing in front of
// this hit, but she blocks the next, lethal one. Removing her now makes
// the clock two hits.
func TestRemovalOpensTheCommanderHit(t *testing.T) {
	in, label := trackTable(t, 14)
	if got := chose(t, in, decide(t, noCommanderTrack(), in)); got == label {
		t.Fatalf("with the switch off the bot already casts %q: the test shows nothing", got)
	}
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != label {
		t.Errorf("chose %q (%q), want %q", chose(t, in, d), d.Reason, label)
	}
}

// The opposite cases hold the removal as before: a second flier still
// blocks the commander, and a 6/6 with 21 to go is three hits from
// lethal whatever blocks it.
func TestRemovalOpensNoCommanderHit(t *testing.T) {
	second := func(v *protocol.GameView) {
		v.Battlefield.Cards = append(v.Battlefield.Cards, creature(cardID(2), 1, "Serra Angel", 4, 4, keywords("flying", "vigilance")))
		v.Battlefield.Count = len(v.Battlefield.Cards)
	}
	for _, tc := range []struct {
		name  string
		power int
		opts  []func(*protocol.GameView)
	}{
		{"another flier blocks it", 14, []func(*protocol.GameView){second}},
		{"a small commander far from lethal", 6, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in, label := trackTable(t, tc.power, tc.opts...)
			on, off := chose(t, in, decide(t, heuristic.New(), in)), chose(t, in, decide(t, noCommanderTrack(), in))
			if on == label || on != off {
				t.Errorf("chose %q with the switch, %q without; want the hold both ways", on, off)
			}
		})
	}
}
