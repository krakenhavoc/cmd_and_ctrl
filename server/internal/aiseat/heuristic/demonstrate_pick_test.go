package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// demonstrate_pick_test.go is #8423: data104's Planechase seed 10410201,
// round 8, cut down. lcc-blood-rites (seat 0) cast Fumigate under
// Strixhaven and copied it; the opponent pick offered seat 2 (30 life, a
// middling board), seat 1 (29 life, the biggest board) and seat 3 (2
// life, nothing), in that order. The copy went to seat 2, offered first.

const demonstrateChoiceID = "00000000-0000-4000-8000-000000008423"

func demonstrateView(reason string, players bool) protocol.GameView {
	opts := []protocol.PickOptionView{{Label: "seat 2"}, {Label: "seat 1"}, {Label: "seat 3"}}
	if players {
		for i, s := range []int{2, 1, 3} {
			opts[i].Player = seatID(s).String()
		}
	}
	return newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(29)), newSeat(2, withLife(30)), newSeat(3, withLife(2))},
		withBattlefield(
			creature(cardID(1), 1, "Dragon", 5, 5),
			creature(cardID(2), 1, "Ogre", 4, 4),
			creature(cardID(3), 1, "Troll", 3, 3),
			creature(cardID(4), 2, "Bear", 2, 2),
		),
		withChoice(protocol.PendingChoiceView{
			ID: demonstrateChoiceID, Kind: "option_pick",
			Chooser: seatID(0).String(), FromPlayer: seatID(0).String(), Count: 1,
			Reason: reason, PickOptions: opts,
		}))
}

func demonstratePolicy(on bool) *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceDemonstrateOpponent = on
	return heuristic.NewWithConfig(cfg)
}

func TestDemonstrateCopyGoesToTheWeakestOpponent(t *testing.T) {
	const q = "Demonstrate — choose an opponent to also copy the spell"
	for _, tc := range []struct {
		name, reason string
		players      bool
		on, off      string
	}{
		{"the Fumigate copy", q, true, "choose seat 3", "choose seat 2"},
		// A prompt whose options name no player keeps the first answer.
		{"options naming no player", q, false, "choose seat 2", "choose seat 2"},
		// Another question with no purpose is left as it was.
		{"another question", "choose an opponent", true, "choose seat 2", "choose seat 2"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := demonstrateView(tc.reason, tc.players)
			var moves []legal.Move
			for i, o := range v.PendingChoices[0].PickOptions {
				moves = append(moves, choiceMove(t, 0, demonstrateChoiceID, "choose "+o.Label, map[string]any{"option_index": i}))
			}
			in := input(0, v, moves...)
			d := decide(t, demonstratePolicy(true), in)
			if got := chose(t, in, d); got != tc.on {
				t.Errorf("on: chose %q (%s), want %q", got, d.Reason, tc.on)
			}
			d = decide(t, demonstratePolicy(false), in)
			if got := chose(t, in, d); got != tc.off {
				t.Errorf("off: chose %q (%s), want %q", got, d.Reason, tc.off)
			}
		})
	}
	if heuristic.BaselineConfig().PriceDemonstrateOpponent {
		t.Fatal("BaselineConfig must leave PriceDemonstrateOpponent off")
	}
}
