package heuristic_test

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// kill_walk_range_test.go pins Config.KillWalkReadsRange (#10235,
// kill_walk_range.go): the next-kill walk passes over a seat whose range
// of influence keeps it from attacking the bot.

func killWalkRangePolicy(on bool) *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.KillWalkReadsRange = on
	return heuristic.NewWithConfig(c)
}

// The emperor on seat 1 is at 10 life and holds Wrath of God. Its own
// general on seat 0 has four 4/4s. The opposing general on seat 3 has
// three 4/4s, 12 power, but a general's range is 1 and seat 3 is two
// seats from the emperor, so it can't attack it. Without the switch the
// walk reads seat 3's 12 as the swing that kills the emperor next, and
// the Wrath (three opposing 4/4s for four of the team's) is "the wipe
// that stops it". With it, nothing that can attack the emperor is
// lethal, and the emperor keeps its general's board.
func TestTheKillWalkSkipsASeatThatCantAttackTheBot(t *testing.T) {
	wrath := cardID(1)
	bf := append([]protocol.CardView{}, manaLands(4, 1, 100)...)
	bf = append(bf, bigArmy(0, 4, 200)...)
	bf = append(bf, bigArmy(3, 3, 300)...)
	mk := func(outSeat2 bool) (v protocol.GameView) {
		seats := emperorRangeSeats()
		seats[1].Life = 10
		seats[1].Hand.Cards = []protocol.CardView{wrathOfGod(wrath, 1)}
		seats[1].Hand.Count = 1
		if outSeat2 {
			seats[2].Eliminated = true
		}
		return newView(seats, withBattlefield(bf...), withTurn(5, 1, "precombat_main"))
	}
	far := mk(false)
	inFar := input(1, far, passMove(1), castMove(t, 1, wrath, "Cast Wrath of God"))
	if d, _ := killWalkRangePolicy(false).Decide(context.Background(), inFar); inFar.Moves[d.Index].Label != "Cast Wrath of God" {
		t.Fatalf("switch off didn't wipe (%+v); the test no longer shows the difference", d)
	}
	if d, _ := killWalkRangePolicy(true).Decide(context.Background(), inFar); inFar.Moves[d.Index].Kind != legal.KindPass {
		t.Errorf("the emperor wiped its general's four 4/4s to stop a general that can't attack it: %+v", inFar.Moves[d.Index].Label)
	}

	// With the emperor's own general on seat 2 out of the game, seat 3
	// sits beside the emperor (counted along the players still in it),
	// and its 12 power is the attack that kills it: the Wrath stops it.
	near := mk(true)
	inNear := input(1, near, passMove(1), castMove(t, 1, wrath, "Cast Wrath of God"))
	if d, _ := killWalkRangePolicy(true).Decide(context.Background(), inNear); inNear.Moves[d.Index].Label != "Cast Wrath of God" {
		t.Errorf("the emperor didn't wipe the adjacent general's lethal board: %+v", inNear.Moves[d.Index].Label)
	}
}

// At a free-for-all table no seat has a limited range, and the switch
// changes nothing.
func TestKillWalkRangeIsInertWithoutRanges(t *testing.T) {
	wrath := cardID(1)
	bf := append(append([]protocol.CardView{}, manaLands(4, 0, 100)...), bigArmy(1, 3, 200)...)
	bf = append(bf, bigArmy(2, 2, 300)...)
	v, moves := wipeInput(t, wrathOfGod(wrath, 0), bf, castMove(t, 0, wrath, "Cast Wrath of God"))
	v.Seats[0].Life = 10
	in := input(0, v, moves...)
	on, off := rankValue(t, killWalkRangePolicy(true), in, "Cast Wrath of God"), rankValue(t, killWalkRangePolicy(false), in, "Cast Wrath of God")
	if !nearly(on, off) {
		t.Errorf("free-for-all: priced %.3f with the switch and %.3f without", on, off)
	}
}
