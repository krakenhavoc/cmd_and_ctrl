package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sweep_emperor_board_test.go pins Config.SweepEmperorBoardOnce (#10064,
// bot317's seed 15831101 round 9, seq 3412): a wipe counts an emperor's
// swept permanents once, as it counts a general's, so a general does not
// trade its own team's board for half as much of the other emperor's.

// emperorWipeInput seats the bot as the general on seat 0 (team 1, seats
// 0–2, emperor on 1) holding a Wiping Stone. mine is how many 2/2s each
// general of its team has, theirs how many the other emperor (seat 4) has;
// every seat is in the bot's range, as it was once seats had left.
func emperorWipeInput(t *testing.T, mine, theirs int) aiseat.Input {
	t.Helper()
	seats := emperorSeats()
	for i := range seats {
		seats[i].Life = 40
	}
	for i := range seats {
		if i != 0 {
			seats[0].InRange = append(seats[0].InRange, seats[i].ID)
		}
	}
	sweep := protocol.SweepView{Matches: "creatures", How: "destroy"}
	stone := protocol.CardView{
		InstanceID: cardID(90), Name: "Wiping Stone",
		Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Artifact", ManaCost: "{3}", KnownByYou: true,
		ActivatedAbilities: []protocol.ActivatedAbilityView{
			{Index: 0, Ref: "own:0", Label: stoneWipe, SorcerySpeed: true,
				Purpose: &protocol.PurposeView{Sweep: &sweep}},
		},
	}
	bf := append(manaLands(4, 0, 100), stone)
	id := 1
	for _, seat := range []int{0, 2} {
		for range mine {
			bf = append(bf, creature(cardID(id), seat, "Bear", 2, 2))
			id++
		}
	}
	bf = append(bf, creature(cardID(id), 1, "Bear", 2, 2))
	id++
	for range theirs {
		bf = append(bf, creature(cardID(id), 4, "Bear", 2, 2))
		id++
	}
	v := newView(seats, withBattlefield(bf...), withTurn(9, 0, "precombat_main"))
	return input(0, v, passMove(0), activate(t, 0, stone.InstanceID, "Wiping Stone: "+stoneWipe, nil))
}

func emperorWipePick(t *testing.T, on bool, in aiseat.Input) string {
	t.Helper()
	cfg := heuristic.DefaultConfig()
	cfg.SweepEmperorBoardOnce = on
	d := decide(t, heuristic.NewWithConfig(cfg), in)
	t.Logf("on=%v: %s", on, d.Reason)
	return in.Moves[d.Index].Label
}

// The Oblivion Stone window cut down: 13 of the team's creatures (six on
// each general, one on its emperor) for the other emperor's 10.
func TestAGeneralDoesNotWipeItsTeamForTheOtherEmperorsSmallerBoard(t *testing.T) {
	in := emperorWipeInput(t, 6, 10)
	if got := emperorWipePick(t, true, in); got != "Pass priority" {
		t.Errorf("13 of its team's creatures for the other emperor's 10: chose %q, want to pass", got)
	}
	if got := emperorWipePick(t, false, in); got == "Pass priority" {
		t.Errorf("switch off: passed too; the test no longer shows the difference")
	}
}

// A wipe that takes much more of the other emperor's board is still made.
func TestAGeneralStillWipesTheOtherEmperorsBiggerBoard(t *testing.T) {
	in := emperorWipeInput(t, 1, 14)
	if got := emperorWipePick(t, true, in); got != "Wiping Stone: "+stoneWipe {
		t.Errorf("3 of its team's creatures for the other emperor's 14: chose %q, want the wipe", got)
	}
}

func TestSweepEmperorBoardOnceIsOffInTheBaseline(t *testing.T) {
	if heuristic.BaselineConfig().SweepEmperorBoardOnce || !heuristic.DefaultConfig().SweepEmperorBoardOnce {
		t.Error("SweepEmperorBoardOnce must be on in DefaultConfig and off in BaselineConfig")
	}
}

// emperorTradeInput is bot317's Bane of Progress window (seed 15831101,
// round 10, seq 3632) cut down: the bot is the emperor on seat 1, its
// wipe takes two of its general's (seat 0) permanents and two of the
// other emperor's (seat 4), everyone on 40 life. The window's wipe took
// artifacts and enchantments; 2/2s stand in for them, since the price
// reads the board and not the card type.
func emperorTradeInput(t *testing.T) aiseat.Input {
	t.Helper()
	seats := emperorSeats()
	for i := range seats {
		seats[i].Life = 40
		if i != 1 {
			seats[1].InRange = append(seats[1].InRange, seats[i].ID)
		}
	}
	sweep := protocol.SweepView{Matches: "creatures", How: "destroy"}
	stone := protocol.CardView{
		InstanceID: cardID(90), Name: "Wiping Stone",
		Owner: seatID(1).String(), Controller: seatID(1).String(),
		TypeLine: "Artifact", ManaCost: "{3}", KnownByYou: true,
		ActivatedAbilities: []protocol.ActivatedAbilityView{
			{Index: 0, Ref: "own:0", Label: stoneWipe, SorcerySpeed: true,
				Purpose: &protocol.PurposeView{Sweep: &sweep}},
		},
	}
	bf := append(manaLands(4, 1, 100), stone,
		creature(cardID(1), 0, "Bear", 2, 2), creature(cardID(2), 0, "Bear", 2, 2),
		creature(cardID(3), 4, "Bear", 2, 2), creature(cardID(4), 4, "Bear", 2, 2))
	v := newView(seats, withBattlefield(bf...), withTurn(10, 1, "precombat_main"))
	return input(1, v, passMove(1), activate(t, 1, stone.InstanceID, "Wiping Stone: "+stoneWipe, nil))
}

// Two of its general's for two of the other emperor's is an even trade
// (+0.31 at 1× in the window), not the +8.23 the doubled board made it,
// so the emperor holds the wipe.
func TestAnEmperorDoesNotWipeItsGeneralsBoardOneForOne(t *testing.T) {
	in := emperorTradeInput(t)
	if got := emperorWipePick(t, true, in); got != "Pass priority" {
		t.Errorf("its general's 2 for the other emperor's 2: chose %q, want to pass", got)
	}
	if got := emperorWipePick(t, false, in); got == "Pass priority" {
		t.Errorf("switch off: passed too; the test no longer shows the difference")
	}
}
