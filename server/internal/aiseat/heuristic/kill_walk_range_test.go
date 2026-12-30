package heuristic_test

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// kill_walk_range_test.go pins kill_walk_range.go (#10235): the
// next-kill walk passes over a seat whose range of influence keeps it
// from attacking the bot.

// The emperor on seat 1 is at 10 life and holds Wrath of God. Its own
// general on seat 0 has four 4/4s. The opposing general on seat 3 has
// three 4/4s, 12 power, but a general's range is 1 and seat 3 is two
// seats from the emperor, so it can't attack it. Read as a swing at the
// emperor, seat 3's 12 made the Wrath (three opposing 4/4s for four of
// the team's) "the wipe that stops the attack that kills me next". Now
// nothing that can attack the emperor is lethal, and it keeps its
// general's board. With the emperor's own general on seat 2 out, seat 3
// sits beside the emperor and the same Wrath is cast.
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
	pol := heuristic.NewWithConfig(heuristic.DefaultConfig())
	far := mk(false)
	inFar := input(1, far, passMove(1), castMove(t, 1, wrath, "Cast Wrath of God"))
	if d, _ := pol.Decide(context.Background(), inFar); inFar.Moves[d.Index].Kind != legal.KindPass {
		t.Errorf("the emperor wiped its general's four 4/4s to stop a general that can't attack it: %+v", d)
	}

	// Seat 3 is counted along the players still in the game.
	near := mk(true)
	inNear := input(1, near, passMove(1), castMove(t, 1, wrath, "Cast Wrath of God"))
	if d, _ := pol.Decide(context.Background(), inNear); inNear.Moves[d.Index].Label != "Cast Wrath of God" {
		t.Errorf("the emperor didn't wipe the adjacent general's lethal board: %+v", d)
	}
}

// At a free-for-all table no seat has a limited range: the far seat's
// lethal board is still the attack the wipe stops.
func TestKillWalkRangeIsInertWithoutRanges(t *testing.T) {
	wrath := cardID(1)
	bf := append(append([]protocol.CardView{}, manaLands(4, 0, 100)...), bigArmy(2, 3, 200)...)
	bf = append(bf, bigArmy(0, 2, 300)...)
	v, moves := wipeInput(t, wrathOfGod(wrath, 0), bf, castMove(t, 0, wrath, "Cast Wrath of God"))
	v.Seats[0].Life = 4
	v.Turn.Step = "postcombat_main"
	in := input(0, v, moves...)
	if d, _ := heuristic.NewWithConfig(heuristic.DefaultConfig()).Decide(context.Background(), in); in.Moves[d.Index].Label != "Cast Wrath of God" {
		t.Errorf("free-for-all: the wipe that stops seat 2's lethal swing wasn't cast: %+v", d)
	}
}
