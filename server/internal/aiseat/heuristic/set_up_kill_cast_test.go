package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// set_up_kill_cast_test.go is #9879's Config.CastSetsUpKill
// (set_up_kill_cast.go): a creature cast that completes the bot's next
// swing at a seat is worth more than its body.

func flying(c *protocol.CardView) { c.Abilities = append(c.Abilities, "Flying") }

// setUpKillTable is the bot's postcombat main phase with Ogre 3/3, Orc 3/3
// and Hawk 2/2 (flying), three Mountains, and Centaur (2/2 flying) and
// other in hand. Seat 1 is on life behind three 1/1 ground creatures.
func setUpKillTable(t *testing.T, life int, other protocol.CardView) aiseat.Input {
	t.Helper()
	centaur := creature(cardID(21), 0, "Centaur", 2, 2, flying, func(c *protocol.CardView) { c.ManaCost = "{2}{R}" })
	bf := []protocol.CardView{
		creature(cardID(1), 0, "Ogre", 3, 3),
		creature(cardID(2), 0, "Orc", 3, 3),
		creature(cardID(3), 0, "Hawk", 2, 2, flying),
		creature(cardID(4), 1, "Squire", 1, 1),
		creature(cardID(5), 1, "Page", 1, 1),
		creature(cardID(6), 1, "Knave", 1, 1),
	}
	bf = append(bf, manaLands(3, 0, 100)...)
	v := newView(
		[]protocol.PlayerView{
			newSeat(0, withHand(centaur, other), withLife(30)),
			newSeat(1, withLife(life), withHandCount(2)),
			newSeat(2, withLife(30), withHandCount(2)),
			newSeat(3, withLife(30), withHandCount(2)),
		},
		withBattlefield(bf...),
		withTurn(9, 0, "postcombat_main"),
	)
	return input(0, v, passMove(0),
		castMove(t, 0, centaur.InstanceID, "Cast Centaur"),
		castMove(t, 0, other.InstanceID, "Cast "+other.Name))
}

func setUpKillPolicy(on bool) *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.CastSetsUpKill = on
	return heuristic.NewWithConfig(c)
}

func wurm() protocol.CardView {
	return creature(cardID(22), 0, "Wurm", 5, 5, func(c *protocol.CardView) { c.ManaCost = "{2}{R}" })
}

func setUpKillWalker() protocol.CardView {
	w := walkerCard(cardID(22), 0, "Teferi", 4)
	w.ManaCost = "{2}{R}"
	return w
}

// The 2/2 flier makes next turn's swing 4 past the three 1/1s, which block
// the ground creatures whatever joins them: the seat on 4 dies. The 5/5
// and the planeswalker kill nobody more.
func TestCastCompletesNextTurnsKill(t *testing.T) {
	for _, tc := range []struct {
		name    string
		life    int
		other   protocol.CardView
		on, off string
	}{
		{"a 5/5 beside the flier that kills", 4, wurm(), "Cast Centaur", "Cast Wurm"},
		{"a planeswalker beside the flier that kills", 4, setUpKillWalker(), "Cast Centaur", "Cast Teferi"},
		{"the kill is set up already: the Hawk alone kills a seat on 2", 2, wurm(), "Cast Wurm", "Cast Wurm"},
		{"the flier kills nobody: the seat is on 10", 10, wurm(), "Cast Wurm", "Cast Wurm"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := setUpKillTable(t, tc.life, tc.other)
			d := decide(t, setUpKillPolicy(true), in)
			if got := chose(t, in, d); got != tc.on {
				t.Errorf("on: chose %q (%s), want %q", got, d.Reason, tc.on)
			} else if strings.Contains(d.Reason, "sets up next turn's kill") != (tc.on != tc.off) {
				t.Errorf("on: reason %q, want the set-up note only where the switch changes the pick", d.Reason)
			}
			off := decide(t, setUpKillPolicy(false), in)
			if got := chose(t, in, off); got != tc.off {
				t.Errorf("off: chose %q (%s), want %q", got, off.Reason, tc.off)
			}
		})
	}
}

// The bonus is the bot's own main phase's: in combat, or on an opponent's
// turn, a flash creature's cast is priced as before.
func TestSetUpKillOnlyInTheBotsMainPhase(t *testing.T) {
	in := setUpKillTable(t, 4, wurm())
	in.View.Turn.Step = "end"
	in.View.Turn.ActiveSeat, in.View.Turn.PriorityHolder = 1, 0
	d := decide(t, setUpKillPolicy(true), in)
	if strings.Contains(d.Reason, "sets up next turn's kill") {
		t.Errorf("chose %q (%s): no set-up bonus off the bot's main phase", chose(t, in, d), d.Reason)
	}
}

// BaselineConfig leaves the switch off.
func TestSetUpKillOffInBaseline(t *testing.T) {
	if heuristic.BaselineConfig().CastSetsUpKill {
		t.Error("BaselineConfig().CastSetsUpKill is on")
	}
	if !heuristic.DefaultConfig().CastSetsUpKill {
		t.Error("DefaultConfig().CastSetsUpKill is off")
	}
}
