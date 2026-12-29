package heuristic_test

import (
	"context"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// self_mill_test.go covers #7175's Config.MillsKeepLibrary
// (self_mill.go).

func millsFree() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.MillsKeepLibrary = false })
}

// mayMillBoard is seat 0's upkeep asked Cemetery Tampering's "mill three
// cards?" with `library` cards left.
func mayMillBoard(t *testing.T, library int) ([]legal.Move, protocol.GameView) {
	const id = "may-mill"
	v := newView([]protocol.PlayerView{newSeat(0, withLife(31), withLibraryCount(library)), newSeat(1)},
		withTurn(20, 0, "upkeep"), withBattlefield(lands(4)...),
		withChoice(protocol.PendingChoiceView{
			ID: id, Kind: "confirm", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(), Count: 1,
			Reason: "Cemetery Tampering — mill three cards?", AcceptLabel: "Yes", DeclineLabel: "No",
			AcceptMills: 3,
		}))
	yes := choiceMove(t, 0, id, "Yes", map[string]any{"apply": true})
	no := choiceMove(t, 0, id, "No", map[string]any{"apply": false})
	return []legal.Move{yes, no}, v
}

// 154201 r20: "yes" at a 3-card library, then an empty draw at 31 life.
func TestMayMillKeepsTheLibrary(t *testing.T) {
	cases := []struct {
		library int
		want    string
	}{
		{3, "No"},
		{40, "Yes"},
	}
	for _, tc := range cases {
		moves, v := mayMillBoard(t, tc.library)
		in := input(0, v, moves...)
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != tc.want {
			t.Errorf("at %d cards chose %q, want %q", tc.library, got, tc.want)
		}
	}
	moves, v := mayMillBoard(t, 3)
	in := input(0, v, moves...)
	if got := chose(t, in, decide(t, millsFree(), in)); got != "Yes" {
		t.Errorf("with MillsKeepLibrary off chose %q; the test no longer shows the difference", got)
	}
}

const grovedancerMill = "Skola Grovedancer: {2}{G}: Mill a card."

// grovedancerBoard is seat 0's main phase with Skola Grovedancer's mill
// row and three untapped lands, `library` cards left.
func grovedancerBoard(t *testing.T, library int) ([]legal.Move, protocol.GameView) {
	g := creature(cardID(1), 0, "Skola Grovedancer", 2, 2)
	g.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Label: "{2}{G}: Mill a card.", ManaCost: "{2}{G}",
		Purpose: &protocol.PurposeView{Answers: &[]string{"value"}, SelfMills: 1},
	}}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(31), withLibraryCount(library)), newSeat(1)},
		withTurn(19, 0, "postcombat_main"), withBattlefield(append([]protocol.CardView{g}, lands(3)...)...))
	return []legal.Move{passMove(0), activateMove(t, 0, cardID(1), grovedancerMill, nil)}, v
}

// rowRank is the Rank entry for move 1, the mill row.
func rowRank(t *testing.T, pol *heuristic.Policy, in aiseat.Input) heuristic.Candidate {
	t.Helper()
	for _, c := range pol.Rank(context.Background(), in) {
		if c.Index == 1 {
			return c
		}
	}
	t.Fatalf("the mill row is not ranked")
	return heuristic.Candidate{}
}

// 154201 r19: the Grovedancer milled five times as a mana sink at about
// 20 cards.
func TestSelfMillRowKeepsTheLibrary(t *testing.T) {
	moves, v := grovedancerBoard(t, 2)
	in := input(0, v, moves...)
	on, off := rowRank(t, heuristic.New(), in), rowRank(t, millsFree(), in)
	if !strings.Contains(on.Reason, "#7175") || on.Value >= off.Value {
		t.Errorf("at 2 cards the row is %+v, want it declined below the switch-off price %+v", on, off)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == grovedancerMill {
		t.Errorf("at 2 cards chose %q, want to keep the library", got)
	}
	// At a deep library the switch changes nothing.
	moves, v = grovedancerBoard(t, 40)
	in = input(0, v, moves...)
	if on, off := rowRank(t, heuristic.New(), in), rowRank(t, millsFree(), in); on != off {
		t.Errorf("at 40 cards the row is %+v, want %+v as with the switch off", on, off)
	}
}

const onyxLookPlus = "Professor Onyx: +1: You lose 1 life. Look at the top three cards of your library. Put one of them into your hand and the rest into your graveyard."

// onyxLookWindow is seat 0's main phase with Professor Onyx on 5 loyalty, its
// +1 declaring the two cards it bins (Purpose.SelfMills 2), `library`
// cards left.
func onyxLookWindow(t *testing.T, library int) aiseat.Input {
	w := walkerView(cardID(1), 0, 5)
	w.Name, w.StartingLoyalty = "Professor Onyx", 5
	w.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Ref: "own:0", Label: strings.TrimPrefix(onyxLookPlus, "Professor Onyx: "), SorcerySpeed: true,
		LoyaltyCost: loyaltyp(1), Purpose: &protocol.PurposeView{SelfMills: 2},
	}}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(55), withLibraryCount(library)), newSeat(1)},
		withBattlefield(w), withTurn(14, 0, "precombat_main"))
	return input(0, v, passMove(0), walkerRow(t, w, 0, 1, onyxLookPlus))
}

// #10152, seeds 16801006 (4 cards) and 16801016 (5 cards): dsc-death-toll
// fired Onyx's +1 on a nearly empty library and lost to an empty draw at
// 55 and 30 life. At a deep library the +1 is priced as before.
func TestOnyxPlusKeepsTheLibrary(t *testing.T) {
	for _, library := range []int{4, 5} {
		in := onyxLookWindow(t, library)
		if got := chose(t, in, decide(t, heuristic.New(), in)); got == onyxLookPlus {
			t.Errorf("at %d cards chose %q, want to keep the library", library, got)
		}
		if got := chose(t, in, decide(t, millsFree(), in)); got != onyxLookPlus {
			t.Errorf("at %d cards with MillsKeepLibrary off chose %q; the test no longer shows the difference", library, got)
		}
	}
	in := onyxLookWindow(t, 40)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != onyxLookPlus {
		t.Errorf("at 40 cards chose %q, want the +1", got)
	}
	if on, off := rankValue(t, heuristic.New(), in, onyxLookPlus), rankValue(t, millsFree(), in, onyxLookPlus); on != off {
		t.Errorf("at 40 cards the +1 is %.3f, want %.3f as with the switch off", on, off)
	}
}
