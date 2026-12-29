package heuristic_test

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sweep_team_kill_test.go pins Config.SweepKeepsTeamKill (#10054,
// sweep_team_kill.go): a sweep that takes the creatures the team's next
// swing kills the last opposing emperor with is charged that kill.

func noTeamKillSweep(c *heuristic.Config) { c.SweepKeepsTeamKill = false }

// lateEmperorSeats is emperorSeats in its last rounds, as seed 15831105
// had it: seats 0, 3 and 5 are out, so the bot's emperor (seat 1), its
// general (seat 2) and the other emperor (seat 4) each have the other two
// in range.
func lateEmperorSeats(theirLife int) []protocol.PlayerView {
	seats := emperorSeats()
	for _, i := range []int{0, 3, 5} {
		seats[i].Eliminated, seats[i].Life = true, 0
	}
	seats[1].Life, seats[2].Life, seats[4].Life = 44, 36, theirLife
	seats[1].InRange = []string{seatID(2).String(), seatID(4).String()}
	seats[2].InRange = []string{seatID(1).String(), seatID(4).String()}
	seats[4].InRange = []string{seatID(1).String(), seatID(2).String()}
	return seats
}

// teamKillWipe is the bot's emperor (seat 1) in its precombat main with
// Wrath of God, its general's n 2/2s and the other emperor's six 8/8s.
func teamKillWipe(t *testing.T, theirLife, n int) aiseat.Input {
	wrath := cardID(1)
	bf := append([]protocol.CardView{}, manaLands(4, 1, 100)...)
	for i := range n {
		bf = append(bf, creature(cardID(200+i), 2, "Squirrel", 2, 2))
	}
	for i := range 6 {
		bf = append(bf, creature(cardID(300+i), 4, "Giant", 8, 8))
	}
	seats := lateEmperorSeats(theirLife)
	seats[1].Hand.Cards = []protocol.CardView{wrathOfGod(wrath, 1)}
	seats[1].Hand.Count = 1
	v := newView(seats, withBattlefield(bf...), withTurn(75, 1, "precombat_main"))
	return input(1, v, passMove(1), castMove(t, 1, wrath, "Cast Wrath of God"))
}

// Seed 15831105, round 14: the general's 20 creatures get 28 past six
// blockers at an emperor on 10, and the general's turn comes first. The
// wipe takes that kill, so the emperor holds it.
func TestAnEmperorDoesNotWipeItsGeneralsKill(t *testing.T) {
	in := teamKillWipe(t, 10, 20)
	if got := chose(t, in, decide(t, withConfig(noTeamKillSweep), in)); got != "Cast Wrath of God" {
		t.Fatalf("with the switch off the emperor chose %q; the test shows nothing", got)
	}
	if got := rankValue(t, heuristic.New(), in, "Cast Wrath of God"); got >= 0 {
		t.Errorf("the wipe that takes the general's kill priced %.2f, want below passing", got)
	}
	if d, _ := heuristic.New().Decide(context.Background(), in); in.Moves[d.Index].Label != "Pass priority" {
		t.Errorf("the emperor chose %q, want to keep its general's kill", in.Moves[d.Index].Label)
	}
}

// Guard: at 40 life the swing doesn't kill, and the wipe is priced by the
// boards alone, as before.
func TestAnEmperorStillWipesWhenItsGeneralHasNoKill(t *testing.T) {
	in := teamKillWipe(t, 40, 20)
	on := rankValue(t, heuristic.New(), in, "Cast Wrath of God")
	off := rankValue(t, withConfig(noTeamKillSweep), in, "Cast Wrath of God")
	if on != off {
		t.Errorf("no kill on board, yet the switch moved the wipe: %.2f on, %.2f off", on, off)
	}
}
