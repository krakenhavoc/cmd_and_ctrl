package heuristic_test

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// emperor_range_test.go pins Config.EmperorSweepRange (#8523,
// emperor_range.go): CR 801.10 spares every permanent out of the
// caster's range of influence, so a wipe is priced by what it reaches.

// emperorRangeSeats is emperorSeats with each seat's InRange filled as
// the engine fills it at six seats (CR 809.3a, 809.6a's seating).
func emperorRangeSeats() []protocol.PlayerView {
	seats := emperorSeats()
	for i := range seats {
		r := seats[i].RangeOfInfluence
		for j := range seats {
			d := (i - j + 6) % 6
			if d > 3 {
				d = 6 - d
			}
			if j != i && d <= r {
				seats[i].InRange = append(seats[i].InRange, seats[j].ID)
			}
		}
	}
	return seats
}

func sweepRangePolicy(on bool) *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.EmperorSweepRange = on
	return heuristic.NewWithConfig(c)
}

// The general on seat 0 (range 1) holds Wrath of God. Its own emperor on
// seat 1 has three 4/4s and the opposing general beside it on seat 5 one
// 2/2. The other team's emperor and far general, seats 4 and 3, have
// eight 4/4s between them, all out of seat 0's range, which Wrath can't
// touch (CR 801.10). Priced by the whole table, the wipe looks like it
// takes eight opposing 4/4s for three of the team's; priced by what it
// reaches, it takes three of the team's for one 2/2, and the bot passes.
func TestAGeneralsWipeIsPricedByItsRange(t *testing.T) {
	wrath := cardID(1)
	bf := append([]protocol.CardView{}, manaLands(4, 0, 100)...)
	bf = append(bf, bigArmy(1, 3, 200)...)
	bf = append(bf, creature(cardID(300), 5, "Bear", 2, 2))
	bf = append(bf, bigArmy(3, 4, 400)...)
	bf = append(bf, bigArmy(4, 4, 500)...)
	seats := emperorRangeSeats()
	seats[0].Hand.Cards = []protocol.CardView{wrathOfGod(wrath, 0)}
	seats[0].Hand.Count = 1
	v := newView(seats, withBattlefield(bf...), withTurn(5, 0, "precombat_main"))
	in := input(0, v, passMove(0), castMove(t, 0, wrath, "Cast Wrath of God"))

	if d, _ := sweepRangePolicy(false).Decide(context.Background(), in); in.Moves[d.Index].Label != "Cast Wrath of God" {
		t.Fatalf("switch off passed (%+v); the test no longer shows the difference", d)
	}
	if got := rankValue(t, sweepRangePolicy(true), in, "Cast Wrath of God"); got >= 0 {
		t.Errorf("a wipe that reaches three of the team's 4/4s and one opposing 2/2 priced %.3f, want below zero", got)
	}
	if d, _ := sweepRangePolicy(true).Decide(context.Background(), in); in.Moves[d.Index].Kind != legal.KindPass {
		t.Errorf("the general wiped its own emperor's board: %+v", in.Moves[d.Index].Label)
	}

	// The emperor on seat 1 (range 2) reaches both opposing generals but
	// not the other emperor: with the far armies on seats 3 and 5 it
	// still wipes them.
	bf2 := append([]protocol.CardView{}, manaLands(4, 1, 100)...)
	bf2 = append(bf2, bigArmy(3, 4, 400)...)
	bf2 = append(bf2, bigArmy(5, 4, 500)...)
	seats2 := emperorRangeSeats()
	seats2[1].Hand.Cards = []protocol.CardView{wrathOfGod(wrath, 1)}
	seats2[1].Hand.Count = 1
	v2 := newView(seats2, withBattlefield(bf2...), withTurn(5, 1, "precombat_main"))
	in2 := input(1, v2, passMove(1), castMove(t, 1, wrath, "Cast Wrath of God"))
	if d, _ := sweepRangePolicy(true).Decide(context.Background(), in2); in2.Moves[d.Index].Label != "Cast Wrath of God" {
		t.Errorf("the emperor didn't wipe eight opposing 4/4s in its range: %+v", in2.Moves[d.Index].Label)
	}
}

// At a free-for-all table no seat has a limited range, and the switch
// changes nothing.
func TestSweepRangeIsInertWithoutRanges(t *testing.T) {
	wrath := cardID(1)
	bf := append(append([]protocol.CardView{}, manaLands(4, 0, 100)...), bigArmy(1, 3, 200)...)
	bf = append(bf, bigArmy(2, 2, 300)...)
	v, moves := wipeInput(t, wrathOfGod(wrath, 0), bf, castMove(t, 0, wrath, "Cast Wrath of God"))
	in := input(0, v, moves...)
	on, off := rankValue(t, sweepRangePolicy(true), in, "Cast Wrath of God"), rankValue(t, sweepRangePolicy(false), in, "Cast Wrath of God")
	if !nearly(on, off) {
		t.Errorf("free-for-all: priced %.3f with the switch and %.3f without", on, off)
	}
}
