package heuristic_test

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// decline_up_to_test.go is #7651's Config.DeclineUpToPicks: a trigger's
// "up to one target" answered with no target.

func forcedUpToPicks() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.DeclineUpToPicks = false
	return heuristic.NewWithConfig(c)
}

const noTarget = "no target"

// upToInput is a pick_target prompt over cards, the moves as the enumerator
// lists them: one per card, then the answer with no target.
func upToInput(t *testing.T, pt protocol.LegalTargetsView, source string, bf []protocol.CardView, cands ...protocol.CardView) aiseat.Input {
	t.Helper()
	var moves []legal.Move
	for _, c := range cands {
		pt.Cards = append(pt.Cards, c.InstanceID)
		moves = append(moves, choiceMove(t, 0, "up-to", c.Name, map[string]any{"target": cardTarget(c.InstanceID)}))
	}
	none := choiceMove(t, 0, "up-to", noTarget, map[string]any{"targets": []any{}})
	none.AlwaysLegal = true
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(bf...),
		withTurn(6, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: "up-to", Kind: "pick_target", Chooser: seatID(0).String(), Reason: "up to one target creature",
			Source: source, PickTarget: &pt,
		}))
	return input(0, v, append(moves, none)...)
}

func TestUpToOneTargetIsDeclinedOnlyWhenEveryPickHurts(t *testing.T) {
	src := creature(cardID(1), 0, "Source", 2, 3)
	mine := creature(cardID(2), 0, "Mine", 4, 4)
	theirs := creature(cardID(3), 1, "Theirs", 4, 4)
	board := []protocol.CardView{src, mine, theirs}
	one := func(harmful, beneficial bool) protocol.LegalTargetsView {
		return protocol.LegalTargetsView{Max: 1, Harmful: harmful, Beneficial: beneficial}
	}
	for _, tc := range []struct {
		name  string
		pt    protocol.LegalTargetsView
		cands []protocol.CardView
		want  string
		off   string
	}{
		{"a harmful clause with only its own creature", one(true, false), []protocol.CardView{mine}, noTarget, "Mine"},
		{"a harmful clause with an opponent's creature", one(true, false), []protocol.CardView{mine, theirs}, "Theirs", "Theirs"},
		{"a helpful clause with only an opponent's creature", one(false, true), []protocol.CardView{theirs}, noTarget, "Theirs"},
		{"a helpful clause with its own creature", one(false, true), []protocol.CardView{theirs, mine}, "Mine", "Mine"},
		// Nothing says what the trigger does: the pick is not given up.
		{"an unread clause with only its own creature", one(false, false), []protocol.CardView{mine}, "Mine", "Mine"},
		{"an unread clause with an opponent's creature", one(false, false), []protocol.CardView{theirs}, "Theirs", "Theirs"},
		// "Up to two" with one candidate is the same list.
		{"up to two with only its own creature", protocol.LegalTargetsView{Max: 2, Harmful: true}, []protocol.CardView{mine}, noTarget, "Mine"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := upToInput(t, tc.pt, src.InstanceID, board, tc.cands...)
			if got := chose(t, in, decide(t, heuristic.New(), in)); got != tc.want {
				t.Errorf("the heuristic chose %q, want %q", got, tc.want)
			}
			if got := chose(t, in, decide(t, forcedUpToPicks(), in)); got != tc.off {
				t.Errorf("with DeclineUpToPicks off it chose %q, want %q", got, tc.off)
			}
		})
	}
}

// A candidate priced at exactly nothing wins the tie: a graveyard card the
// view does not describe, which no reader can price.
func TestAnUpToPickPricedAtNothingIsStillTaken(t *testing.T) {
	src := creature(cardID(1), 0, "Source", 2, 3)
	unseen := creature(cardID(9), 1, "Unseen", 0, 0)
	for _, helps := range []bool{false, true} {
		in := upToInput(t, protocol.LegalTargetsView{Max: 1, Beneficial: helps}, src.InstanceID, []protocol.CardView{src}, unseen)
		pol := heuristic.New()
		cands := pol.Rank(context.Background(), in)
		if len(cands) != 2 || cands[0].Value != 0 || cands[1].Value != 0 {
			t.Fatalf("ranked %+v, want both answers at 0", cands)
		}
		if got := chose(t, in, decide(t, pol, in)); got != "Unseen" {
			t.Errorf("beneficial %v: the heuristic chose %q, want the pick", helps, got)
		}
	}
}
