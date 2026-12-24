package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cast_loop_test.go is Config.StopCastLoops (data70, cast_loop.go): the
// policy stops casting the same move past castLoopCap times in one turn.

// vampireLoop is seed 7007407's loop cut down: the bot's postcombat main
// phase of turn `turn`, with the same creature cast on offer every
// window, as Oathsworn Vampire was from the graveyard once Marauding
// Raptor had killed it and Pitiless Plunderer had paid for the next one.
func vampireLoop(t *testing.T, turn int) aiseat.Input {
	t.Helper()
	vamp := handCreature(cardID(1), 0, "{B}")
	v := newView([]protocol.PlayerView{newSeat(0, withHand(vamp)), newSeat(1)},
		withBattlefield(manaLands(2, 0, 100)...),
		withTurn(turn, 0, "postcombat_main"))
	return input(0, v, passMove(0), castMove(t, 0, vamp.InstanceID, "Cast Oathsworn Vampire from graveyard"))
}

func TestCastLoopStopsAtTheCap(t *testing.T) {
	const cast = "Cast Oathsworn Vampire from graveyard"
	p := heuristic.New()
	in := vampireLoop(t, 11)
	for i := 1; i <= 25; i++ {
		if got := chose(t, in, decide(t, p, in)); got != cast {
			t.Fatalf("cast %d chose %q, want the cast: below the cap a cast prices as before", i, got)
		}
	}
	if got := chose(t, in, decide(t, p, in)); got != "Pass priority" {
		t.Errorf("the 26th cast in one turn chose %q, want the loop stopped", got)
	}
	next := vampireLoop(t, 12)
	if got := chose(t, next, decide(t, p, next)); got != cast {
		t.Errorf("a new turn chose %q, want the count reset", got)
	}
	off := withConfig(func(c *heuristic.Config) { c.StopCastLoops = false })
	for i := 1; i <= 26; i++ {
		if got := chose(t, in, decide(t, off, in)); got != cast {
			t.Fatalf("with StopCastLoops off cast %d chose %q: the test shows nothing", i, got)
		}
	}
	if heuristic.BaselineConfig().StopCastLoops {
		t.Error("BaselineConfig must cast as before")
	}
}
