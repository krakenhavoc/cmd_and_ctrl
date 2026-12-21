package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// killGuardTable is the bot (seat 0) in its own main phase, four lands
// untapped, three 4/4s that came in this turn, and Counterspell and a 4/4
// for four in hand. Seat 1 is at `life` with a 2/2 and five cards; seat
// 2 is at `other` life (eliminated when 0), seat 3 is out.
func killGuardTable(t *testing.T, life, other int) aiseat.Input {
	t.Helper()
	cards := manaLands(4, 0, 100)
	for i := range 3 {
		c := creature(cardID(10+i), 0, "Troll", 4, 4)
		c.SummoningSick = true
		cards = append(cards, c)
	}
	cards = append(cards, creature(cardID(20), 1, "Bear", 2, 2))
	body := creature(cardID(2), 0, "Ogre", 4, 4)
	body.ManaCost = "{2}{R}{R}"
	seat2 := newSeat(2, withEliminated())
	if other > 0 {
		seat2 = newSeat(2, withHandCount(5), withLife(other))
	}
	v := newView(
		[]protocol.PlayerView{
			newSeat(0, withHand(counterspell(cardID(1)), body), withLife(40)),
			newSeat(1, withHandCount(5), withLife(life)),
			seat2,
			newSeat(3, withEliminated()),
		},
		withBattlefield(cards...), withTurn(20, 0, "precombat_main"),
	)
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), castMove(t, 0, cardID(2), "Cast Ogre"))
}

// #6770 (Config.CounterGuardsKill), judged-9685ef5d-1999-s2's shape: the
// three 4/4s swing for 8 past the Bear next turn, and the one opponent
// left is on 7. Its next spell is all that stands between the bot and
// the win, so Counterspell's mana stays open instead of the 4/4.
func TestCounterspellGuardsASetUpKill(t *testing.T) {
	in := killGuardTable(t, 7, 0)
	off := heuristic.DefaultConfig()
	off.CounterGuardsKill = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "Cast Ogre" {
		t.Fatalf("without the guard the heuristic chose %q: the test shows nothing", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" || !strings.Contains(d.Reason, "Counterspell") {
		t.Errorf("chose %q (%q), want Counterspell's mana held up", got, d.Reason)
	}
}

// At 30 life the swing does not kill: the 4/4 is cast.
func TestCounterspellGuardsNoKillOutOfReach(t *testing.T) {
	in := killGuardTable(t, 30, 0)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Ogre" {
		t.Errorf("chose %q with the opponent on 30, want the 4/4 cast", got)
	}
}

// With two opponents left the swing is shared, so no kill is set up.
func TestCounterspellGuardsOnlyTheLastOpponent(t *testing.T) {
	in := killGuardTable(t, 7, 7)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Ogre" {
		t.Errorf("chose %q with two opponents left, want the 4/4 cast", got)
	}
}

func TestCounterGuardsKillIsOffInBaselineConfig(t *testing.T) {
	if heuristic.BaselineConfig().CounterGuardsKill || !heuristic.DefaultConfig().CounterGuardsKill {
		t.Error("CounterGuardsKill: want on in DefaultConfig and off in BaselineConfig")
	}
}
