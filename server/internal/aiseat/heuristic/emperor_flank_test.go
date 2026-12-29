package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// emperor_flank_test.go pins Config.EmperorDeployByNeed (judged122,
// #9792, emperor_flank.go): the emperor on seat 1 arms the general facing the
// bigger board. Seat 0 sits beside seat 5 and seat 2 beside seat 3.

func flankPolicy(on bool) *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.HoldInstantRemoval = false
	c.EmperorDeployByNeed = on
	return heuristic.NewWithConfig(c)
}

func flankInput(t *testing.T, cards ...protocol.CardView) (string, string) {
	t.Helper()
	ogre := creature(cardID(1), 1, "Hill Giant", 3, 3)
	v := newView(emperorSeats(), withBattlefield(append([]protocol.CardView{ogre}, cards...)...), withTurn(3, 1, "precombat_main"))
	in := input(1, v, passMove(1),
		deployTo(t, 1, ogre.InstanceID, "Hill Giant", 0), deployTo(t, 1, ogre.InstanceID, "Hill Giant", 2))
	return chose(t, in, decide(t, flankPolicy(true), in)), chose(t, in, decide(t, flankPolicy(false), in))
}

// Seat 3 has a 5/5 beside seat 2, and seat 5 has nothing beside seat 0:
// the Hill Giant goes to seat 2. Before, it went to seat 0, listed first.
func TestTheEmperorArmsTheGeneralUnderPressure(t *testing.T) {
	on, off := flankInput(t, creature(cardID(30), 3, "Craw Wurm", 5, 5))
	if on != "Deploy Hill Giant to Seat2" {
		t.Errorf("chose %q, want the Hill Giant sent to seat 2, facing the 5/5", on)
	}
	if off != "Deploy Hill Giant to Seat0" {
		t.Errorf("switch off chose %q, want the first listed general; the test no longer shows the difference", off)
	}
}

// The general's own board counts against its need: seat 0 faces a 4/4
// with nothing, seat 2 faces a 5/5 with a 6/6 of its own.
func TestTheEmperorCountsTheGeneralsOwnBoard(t *testing.T) {
	on, _ := flankInput(t,
		creature(cardID(30), 3, "Craw Wurm", 5, 5),
		creature(cardID(31), 2, "Wurm Calf", 6, 6),
		creature(cardID(32), 5, "Ogre Brute", 4, 4))
	if on != "Deploy Hill Giant to Seat0" {
		t.Errorf("chose %q, want seat 0, the general with no board facing a 4/4", on)
	}
}

// Even boards: the general on lower life gets the creature.
func TestTheEmperorArmsTheLowerLifeGeneralOnATie(t *testing.T) {
	ogre := creature(cardID(1), 1, "Hill Giant", 3, 3)
	seats := emperorSeats()
	seats[2].Life = 12
	v := newView(seats, withBattlefield(ogre), withTurn(3, 1, "precombat_main"))
	in := input(1, v, passMove(1),
		deployTo(t, 1, ogre.InstanceID, "Hill Giant", 0), deployTo(t, 1, ogre.InstanceID, "Hill Giant", 2))
	if got := chose(t, in, decide(t, flankPolicy(true), in)); got != "Deploy Hill Giant to Seat2" {
		t.Errorf("chose %q, want seat 2, on 12 life", got)
	}
}
