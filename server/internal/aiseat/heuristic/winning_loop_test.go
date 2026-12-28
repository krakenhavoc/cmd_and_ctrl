package heuristic_test

import (
	"fmt"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// winning_loop_test.go is Config.WinningLoopsRunOn (winning_loop.go,
// bot257): a capped loop of the bot's own runs on while each time round
// lowers the opponents' life and not the bot's.

const drainCast = "Cast Oathsworn Vampire from graveyard"

// drainLoop is data70's Vampire loop at a four-seat table with a death
// drain beside it: after i casts this turn each opponent has lost oppLost(i)
// life and the bot myLost(i).
func drainLoop(t *testing.T, turn, i int, oppLost, myLost func(int) int) aiseat.Input {
	t.Helper()
	vamp := handCreature(cardID(1), 0, "{B}")
	start := 1000
	v := newView([]protocol.PlayerView{
		newSeat(0, withHand(vamp), withLife(start-myLost(i))),
		newSeat(1, withLife(start-oppLost(i))),
		newSeat(2, withLife(start-oppLost(i))),
		newSeat(3, withLife(start-oppLost(i))),
	},
		withBattlefield(manaLands(2, 0, 100)...),
		withTurn(turn, 0, "postcombat_main"))
	return input(0, v, passMove(0), castMove(t, 0, vamp.InstanceID, drainCast))
}

func each(i int) int { return i }
func none(int) int   { return 0 }

// castsMade drives p through the loop on one turn and returns how many
// casts it made before it passed, up to limit.
func castsMade(t *testing.T, p *heuristic.Policy, turn, limit int, oppLost, myLost func(int) int) int {
	t.Helper()
	for i := 0; i < limit; i++ {
		in := drainLoop(t, turn, i, oppLost, myLost)
		if got := chose(t, in, decide(t, p, in)); got != drainCast {
			return i
		}
	}
	return limit
}

func TestADrainingCastLoopRunsPastTheCap(t *testing.T) {
	if got := castsMade(t, heuristic.New(), 11, 120, each, none); got != 120 {
		t.Errorf("a loop draining every opponent stopped after %d casts, want it run on past the cap of 25", got)
	}
}

func TestALoopThatDrainsNobodyStillStopsAtTheCap(t *testing.T) {
	if got := castsMade(t, heuristic.New(), 11, 60, none, none); got != 25 {
		t.Errorf("a loop that moves no life stopped after %d casts, want 25", got)
	}
}

func TestALoopThatStopsDrainingStops(t *testing.T) {
	// The drain runs out at the 40th cast (a Blood Artist removed, say):
	// the next cast past it is the last.
	upTo40 := func(i int) int { return min(i, 40) }
	if got := castsMade(t, heuristic.New(), 11, 120, upTo40, none); got != 41 {
		t.Errorf("a loop whose drain stopped at cast 40 made %d casts, want 41", got)
	}
}

func TestASymmetricDrainLoopStopsAtTheCap(t *testing.T) {
	// Each time round drains the bot as well: running on races itself.
	if got := castsMade(t, heuristic.New(), 11, 60, each, each); got != 25 {
		t.Errorf("a loop draining the bot too made %d casts, want 25", got)
	}
}

func TestADrainingLoopStopsAtTheCeiling(t *testing.T) {
	if got := castsMade(t, heuristic.New(), 11, 450, each, none); got != 400 {
		t.Errorf("an endless drain made %d casts in one turn, want the ceiling of 400", got)
	}
}

func TestADrainingLoopStopsWithTheSwitchOff(t *testing.T) {
	off := withConfig(func(c *heuristic.Config) { c.WinningLoopsRunOn = false })
	if got := castsMade(t, off, 11, 60, each, none); got != 25 {
		t.Errorf("with WinningLoopsRunOn off a draining loop made %d casts, want 25", got)
	}
	if heuristic.BaselineConfig().WinningLoopsRunOn {
		t.Error("BaselineConfig must stop every loop at the cap, as before")
	}
}

func TestAnEliminatedOpponentDoesNotKeepADeadLoopAlive(t *testing.T) {
	// Seat 1 loses a life each time round and leaves the game at the
	// 31st offer (its last point is the 31st cast's progress); nobody else
	// loses life. Its life no longer counts, so the opponents' remaining
	// life does not fall again and the loop stops.
	p := heuristic.New()
	made := 0
	for i := 0; i < 60; i++ {
		vamp := handCreature(cardID(1), 0, "{B}")
		seat1 := newSeat(1, withLife(max(30-i, 0)))
		if i >= 30 {
			seat1 = newSeat(1, withLife(0), withEliminated())
		}
		v := newView([]protocol.PlayerView{newSeat(0, withHand(vamp)), seat1, newSeat(2), newSeat(3)},
			withBattlefield(manaLands(2, 0, 100)...),
			withTurn(11, 0, "postcombat_main"))
		in := input(0, v, passMove(0), castMove(t, 0, vamp.InstanceID, drainCast))
		if chose(t, in, decide(t, p, in)) != drainCast {
			break
		}
		made++
	}
	if made != 31 {
		t.Errorf("made %d casts, want 31: the drain ran to seat 1's elimination and then stopped", made)
	}
}

// drainMay is a "you may" drain trigger of the bot's own, the i-th of a
// turn, with each opponent at 1000 minus oppLost(i).
func drainMay(t *testing.T, p *heuristic.Policy, turn, i int, oppLost func(int) int) string {
	t.Helper()
	choice := fmt.Sprintf("00000000-0000-4000-8000-%012d", 2570000000+turn*1000+i)
	source := fmt.Sprintf("00000000-0000-4000-9000-%012d", 2570000000+turn*1000+i)
	view := newView([]protocol.PlayerView{
		newSeat(0, withLife(1000)),
		newSeat(1, withLife(1000-oppLost(i))),
		newSeat(2, withLife(1000-oppLost(i))),
	},
		withTurn(turn, 0, "postcombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: choice, Kind: "trigger_prompt", Chooser: seatID(0).String(),
			Source: source, Reason: onduReason,
		}))
	no, yes := false, true
	in := input(0, view,
		choiceMove(t, 0, choice, "no", map[string]any{"apply": no}),
		choiceMove(t, 0, choice, "yes", map[string]any{"apply": yes}),
	)
	return chose(t, in, decide(t, p, in))
}

func TestADrainingOptionalLoopRunsPastTheCap(t *testing.T) {
	p := heuristic.New()
	for i := 0; i < 80; i++ {
		if got := drainMay(t, p, 21, i, each); got != "yes" {
			t.Fatalf("prompt %d of a draining loop: %q, want yes", i+1, got)
		}
	}
	q := heuristic.New()
	for i := 0; i < 25; i++ {
		if got := drainMay(t, q, 21, i, none); got != "yes" {
			t.Fatalf("prompt %d: %q, want yes below the cap", i+1, got)
		}
	}
	if got := drainMay(t, q, 21, 25, none); got != "no" {
		t.Errorf("prompt 26 of a loop that drains nobody: %q, want no", got)
	}
}
