package heuristic_test

import (
	"fmt"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// keep_one_test.go: #3615 judged37. Liliana, Dreadhorde General on 11
// loyalty took her +1's Zombie twice where her −9 strips each opponent
// to one permanent of each type: judged-3fdbfb9d-2062-s0 (three seats
// of lands, creatures and rocks) and judged-a1378976-1649-s1 (six 4/4
// Angels beside one seat's lands).

const (
	lilianaPlus  = "Liliana, Dreadhorde General: +1: Create a 2/2 black Zombie creature token."
	lilianaMinus = "Liliana, Dreadhorde General: −4: Each player sacrifices two creatures of their choice."
	lilianaUlt   = "Liliana, Dreadhorde General: −9: Each opponent chooses a permanent they control of each permanent type and sacrifices the rest."
)

// lilianaTable is seat 0 in its main phase with Liliana on `loyalty`,
// her three rows offered (the −9 declared as the catalog declares it),
// and `board` for each opponent.
func lilianaTable(t *testing.T, loyalty int, board func(seat, base int) []protocol.CardView) aiseat.Input {
	t.Helper()
	ult := protocol.ActivatedAbilityView{Index: 2, Ref: "own:2",
		Label:        "−9: Each opponent chooses a permanent they control of each permanent type and sacrifices the rest.",
		SorcerySpeed: true, LoyaltyCost: loyaltyp(-9),
		Purpose: &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "all_permanents", How: "sacrifice",
			OpponentsOnly: true, Partial: true, KeepsOneOfEachType: true}}}
	w := protocol.CardView{
		InstanceID: cardID(1), Name: "Liliana, Dreadhorde General",
		Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Legendary Planeswalker — Liliana", ManaCost: "{4}{B}{B}",
		KnownByYou: true, Counters: map[string]int{"loyalty": loyalty}, StartingLoyalty: 6,
		ActivatedAbilities: []protocol.ActivatedAbilityView{
			{Index: 0, Ref: "own:0", Label: "+1: Create a 2/2 black Zombie creature token.", SorcerySpeed: true,
				LoyaltyCost: loyaltyp(1), Purpose: &protocol.PurposeView{Tokens: 1}},
			{Index: 1, Ref: "own:1", Label: "−4: Each player sacrifices two creatures of their choice.", SorcerySpeed: true,
				LoyaltyCost: loyaltyp(-4)},
			ult,
		},
	}
	bf := []protocol.CardView{w}
	bf = append(bf, forests(6, 10)...)
	bf = append(bf, creature(cardID(30), 0, "Atraxa, Praetors' Voice", 4, 4))
	for s := 1; s <= 3; s++ {
		bf = append(bf, board(s, 100*s)...)
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHandCount(5)), newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4))},
		withBattlefield(bf...), withTurn(41, 0, "precombat_main"),
	)
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), walkerRow(t, w, 0, 1, lilianaPlus), walkerRow(t, w, 1, -4, lilianaMinus),
		walkerRow(t, w, 2, -9, lilianaUlt))
}

// lilianaWideBoard is six lands, three creatures and a mana rock.
func lilianaWideBoard(seat, base int) []protocol.CardView {
	var out []protocol.CardView
	for i := 0; i < 6; i++ {
		out = append(out, land(cardID(base+i), seat))
	}
	for i := 0; i < 3; i++ {
		out = append(out, creature(cardID(base+10+i), seat, fmt.Sprintf("Angel %d", seat*10+i), 4, 4))
	}
	return append(out, artifact(cardID(base+20), seat, "Arcane Signet"))
}

// lilianaSmallBoard is two lands, a 2/2 and a 1/1: the −9 takes a land
// and the 1/1 from each seat.
func lilianaSmallBoard(seat, base int) []protocol.CardView {
	return []protocol.CardView{land(cardID(base), seat), land(cardID(base+1), seat),
		creature(cardID(base+10), seat, fmt.Sprintf("Bear %d", seat), 2, 2),
		creature(cardID(base+11), seat, fmt.Sprintf("Squirrel %d", seat), 1, 1)}
}

func keepOneFlat() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceKeepOneOfEach = false
	// #7720's charge would keep Liliana off 2 loyalty too.
	cfg.PriceExposedLoyalty = false
	return heuristic.NewWithConfig(cfg)
}

// The −9 into three wide boards is taken over the +1, with the switch
// and without it: the declaration is what finds it.
func TestLilianaUltimateStripsWideBoards(t *testing.T) {
	in := lilianaTable(t, 11, lilianaWideBoard)
	for name, p := range map[string]*heuristic.Policy{"on": heuristic.New(), "off": keepOneFlat()} {
		if got := chose(t, in, decide(t, p, in)); got != lilianaUlt {
			t.Errorf("%s: on 11 loyalty against three seats of six lands and three creatures, the heuristic chose %q, want the −9", name, got)
		}
	}
}

// Against two lands, a 2/2 and a 1/1 a seat, the −9 takes one land and
// one 1/1 from each and leaves Liliana on 2. The flat partial price
// counts half of every permanent and fires it; the kept set keeps the
// +1.
func TestLilianaUltimateIntoSmallBoardsWaits(t *testing.T) {
	in := lilianaTable(t, 11, lilianaSmallBoard)
	if got := chose(t, in, decide(t, keepOneFlat(), in)); got != lilianaUlt {
		t.Fatalf("with PriceKeepOneOfEach off the heuristic chose %q: the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != lilianaPlus {
		t.Errorf("the −9 takes one land and one 1/1 a seat; the heuristic chose %q, want the +1", got)
	}
}
