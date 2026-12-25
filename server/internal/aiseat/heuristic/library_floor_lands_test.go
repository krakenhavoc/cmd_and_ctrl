package heuristic_test

import (
	"context"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// library_floor_lands_test.go is #8237's Config.LibraryFloorGatesLands:
// a land drop whose own landfall, or a land search, takes the library
// under the library clock's floor is not made.

func floorLandsOff() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.LibraryFloorGatesLands = false
	return heuristic.NewWithConfig(c)
}

// zimoneFloorBoard is seed 9292602's shape (data92): Zimone, Mystery
// Unraveler's landfall manifest dread (a 2/2 and two cards out of the
// library), a Forest and Kodama's Reach in hand, four lands out and
// `library` cards left on turn `turn`.
func zimoneFloorBoard(turn, library int) protocol.GameView {
	zimone := creature(cardID(1), 0, "Zimone, Mystery Unraveler", 3, 3)
	zimone.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Zimone — landfall: manifest dread",
		Purpose: &protocol.PurposeView{LandfallPayoff: &protocol.LandfallPayoffView{Tokens: 1, Mills: 2}}}}
	forest := land(cardID(50), 0)
	forest.Name, forest.TypeLine = "Forest", "Basic Land — Forest"
	reach := sorcery(cardID(60), 0, "Kodama's Reach", "{2}{G}", &protocol.PurposeView{Lands: 1, Tutors: 1})
	return newView([]protocol.PlayerView{newSeat(0, withLife(41), withLibraryCount(library), withHand(forest, reach)), newSeat(1)},
		withBattlefield(append([]protocol.CardView{zimone}, lands(4)...)...), withTurn(turn, 0, "precombat_main"))
}

// zimoneFloorMoves is passing, the Forest and the Reach.
func zimoneFloorMoves(t *testing.T) []legal.Move {
	return []legal.Move{passMove(0), landMove(t, 0, cardID(50)), castMove(t, 0, cardID(60), "Cast Kodama's Reach")}
}

// rankZimone is the policy's price for each of zimoneFloorMoves at
// `library` cards on turn 10, after it saw the library at 30 and 22 on
// turns 2 and 6: a clock of eight a turn and a floor of sixteen.
func rankZimone(t *testing.T, pol *heuristic.Policy, library int) map[int]heuristic.Candidate {
	t.Helper()
	for i, n := range []int{library + 16, library + 8} {
		decide(t, pol, input(0, zimoneFloorBoard(2+4*i, n), zimoneFloorMoves(t)...))
	}
	out := map[int]heuristic.Candidate{}
	for _, c := range pol.Rank(context.Background(), input(0, zimoneFloorBoard(10, library), zimoneFloorMoves(t)...)) {
		out[c.Index] = c
	}
	return out
}

func TestALandUnderTheLibraryFloorIsNotTaken(t *testing.T) {
	// Round 11 of 9292602: library 14, losing eight a turn.
	on := rankZimone(t, heuristic.New(), 14)
	for _, i := range []int{1, 2} {
		if on[i].Value >= on[0].Value || !strings.Contains(on[i].Reason, "#8237") {
			t.Errorf("at 14 cards move %d is %+v against passing %+v, want it declined for the floor", i, on[i], on[0])
		}
	}
	// The switch off: the Reach is taken, as data92's game took it, and
	// the land drop is priced no lower than passing (the horizon's cost of
	// Zimone's two cards brings it to a tie, not under).
	off := rankZimone(t, floorLandsOff(), 14)
	if off[2].Value <= off[0].Value {
		t.Errorf("switch off: at 14 cards the Reach is %+v against passing %+v, want it taken", off[2], off[0])
	}
	if off[1].Value < off[0].Value || off[1].Value <= on[1].Value {
		t.Errorf("switch off: at 14 cards the land is %+v against passing %+v and %+v on, want it at or over passing", off[1], off[0], on[1])
	}
	// A deep library is untouched.
	deep, deepOff := rankZimone(t, heuristic.New(), 40), rankZimone(t, floorLandsOff(), 40)
	for _, i := range []int{1, 2} {
		if deep[i] != deepOff[i] {
			t.Errorf("at 40 cards move %d is %+v, want %+v as with the switch off", i, deep[i], deepOff[i])
		}
	}
}

// Without a landfall row that takes cards the land drop takes none of the
// library, and is played under the floor as before.
func TestALandWithNoLandfallTakeIsPlayedUnderTheFloor(t *testing.T) {
	pol := heuristic.New()
	board := func(turn, library int) protocol.GameView {
		v := zimoneFloorBoard(turn, library)
		v.Battlefield.Cards = v.Battlefield.Cards[1:]
		return v
	}
	decide(t, pol, input(0, board(2, 30), passMove(0), landMove(t, 0, cardID(50))))
	decide(t, pol, input(0, board(6, 22), passMove(0), landMove(t, 0, cardID(50))))
	in := input(0, board(10, 14), passMove(0), landMove(t, 0, cardID(50)))
	if got := chose(t, in, decide(t, pol, in)); got == "Pass priority" {
		t.Errorf("with no landfall row at 14 cards: chose %q, want the land drop", got)
	}
}

const uginPlusOne = "+1: Exile the top card of your library face down and look at it. Create a 2/2 colorless Spirit creature token."

// Ugin, the Ineffable's +1 declares its exiled card as SelfMills, which
// MillsKeepLibrary holds to the same floor: taken at 10 and 15 cards in
// data92.
func TestUginsExileTheTopKeepsTheLibraryFloor(t *testing.T) {
	board := func(turn, library int) protocol.GameView {
		ugin := protocol.CardView{InstanceID: cardID(5), Name: "Ugin, the Ineffable", TypeLine: "Legendary Planeswalker — Ugin",
			Owner: seatID(0).String(), Controller: seatID(0).String(), Counters: map[string]int{"loyalty": 4}}
		ugin.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: uginPlusOne,
			Purpose: &protocol.PurposeView{Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 2, CreatureTokenToughness: 2, SelfMills: 1}}}
		return newView([]protocol.PlayerView{newSeat(0, withLife(41), withLibraryCount(library)), newSeat(1)},
			withBattlefield(append([]protocol.CardView{ugin}, lands(4)...)...), withTurn(turn, 0, "postcombat_main"))
	}
	pick := func(library int) string {
		pol := heuristic.New()
		plus := activateMove(t, 0, cardID(5), uginPlusOne, &legal.MoveCost{Loyalty: 1})
		decide(t, pol, input(0, board(2, library+16), passMove(0), plus))
		decide(t, pol, input(0, board(6, library+8), passMove(0), plus))
		in := input(0, board(10, library), passMove(0), plus)
		return chose(t, in, decide(t, pol, in))
	}
	// The row as it was, with only its 2/2 declared, is taken at 10.
	undeclared := func(library int) string {
		pol := heuristic.New()
		row := func(turn, n int) protocol.GameView {
			v := board(turn, n)
			v.Battlefield.Cards[0].ActivatedAbilities[0].Purpose.SelfMills = 0
			return v
		}
		plus := activateMove(t, 0, cardID(5), uginPlusOne, &legal.MoveCost{Loyalty: 1})
		decide(t, pol, input(0, row(2, library+16), passMove(0), plus))
		decide(t, pol, input(0, row(6, library+8), passMove(0), plus))
		in := input(0, row(10, library), passMove(0), plus)
		return chose(t, in, decide(t, pol, in))
	}
	if got := undeclared(10); got != uginPlusOne {
		t.Errorf("undeclared at 10 cards: chose %q, want the +1 as data92 took it", got)
	}
	if got := pick(10); got == uginPlusOne {
		t.Errorf("at 10 cards losing eight a turn: chose %q, want the library kept", got)
	}
	if got := pick(40); got != uginPlusOne {
		t.Errorf("at 40 cards: chose %q, want the +1", got)
	}
}
