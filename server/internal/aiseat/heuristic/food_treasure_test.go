package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// food_treasure_test.go is #6901's Config.FoodByLife: a Food at low life,
// a Treasure at a healthy one.
func TestFoodOrTreasureByLife(t *testing.T) {
	flat := heuristic.DefaultConfig()
	flat.FoodByLife = false
	for _, tc := range []struct {
		life int
		want string
	}{
		{8, "food"},
		{40, "treasure"},
	} {
		src := creature(cardID(9), 0, "Tireless Provisioner", 3, 2)
		view := newView([]protocol.PlayerView{newSeat(0, withLife(tc.life)), newSeat(1)},
			withBattlefield(src),
			withTurn(6, 0, "precombat_main"),
			withChoice(protocol.PendingChoiceView{
				ID: "tok", Kind: "option_pick", Chooser: seatID(0).String(), Source: src.InstanceID,
				Reason:      "Tireless Provisioner — create a Food token or a Treasure token",
				PickOptions: []protocol.PickOptionView{{Label: "Create a Treasure token"}, {Label: "Create a Food token"}},
			}))
		in := input(0, view,
			choiceMove(t, 0, "tok", "treasure", map[string]any{"option_index": 0}),
			choiceMove(t, 0, "tok", "food", map[string]any{"option_index": 1}),
		)
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != tc.want {
			t.Errorf("at %d life the heuristic chose %q, want %q", tc.life, got, tc.want)
		}
		if got := chose(t, in, decide(t, heuristic.NewWithConfig(flat), in)); got != "treasure" {
			t.Errorf("at %d life with FoodByLife off the heuristic chose %q; the first option should win as before", tc.life, got)
		}
	}
}

// TestThirdDoctorsBareTokenOptions is #7699's Config.FoodBareLabels: The
// Third Doctor labels its options bare "Clue", "Food" and "Treasure", which
// FoodByLife did not read, so the Clue, listed first, always won (7 of 7
// in data58's games). Maître Tree's Treasure and Food beside a Squirrel and
// a Beast keep their old answer.
func TestThirdDoctorsBareTokenOptions(t *testing.T) {
	bareOff := heuristic.DefaultConfig()
	bareOff.FoodBareLabels = false
	window := func(life int, hand []protocol.CardView, reason string, labels ...string) aiseat.Input {
		src := creature(cardID(9), 0, "The Third Doctor", 3, 3)
		opts := make([]protocol.PickOptionView, len(labels))
		for i, l := range labels {
			opts[i] = protocol.PickOptionView{Label: l}
		}
		view := newView([]protocol.PlayerView{newSeat(0, withLife(life), withHand(hand...)), newSeat(1)},
			withBattlefield(append(manaLands(2, 0, 90), src)...),
			withTurn(4, 0, "precombat_main"),
			withChoice(protocol.PendingChoiceView{
				ID: "tok", Kind: "option_pick", Chooser: seatID(0).String(), Source: src.InstanceID,
				Reason: reason, PickOptions: opts,
			}))
		var moves []legal.Move
		for i, l := range labels {
			moves = append(moves, choiceMove(t, 0, "tok", l, map[string]any{"option_index": i}))
		}
		return input(0, view, moves...)
	}
	const doctor = "The Third Doctor — create a Clue, a Food or a Treasure token?"
	bigSpell := spellInHand(cardID(20), "Ulamog's Crusher", "Creature — Eldrazi", "{8}")
	for _, tc := range []struct {
		name string
		life int
		hand []protocol.CardView
		want string
	}{
		{"low life takes the Food", 6, nil, "Food"},
		{"a hand the lands can't cast takes the Treasure", 40, []protocol.CardView{bigSpell}, "Treasure"},
	} {
		in := window(tc.life, tc.hand, doctor, "Clue", "Food", "Treasure")
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != tc.want {
			t.Errorf("%s: chose %q, want %q", tc.name, got, tc.want)
		}
		if got := chose(t, in, decide(t, heuristic.NewWithConfig(bareOff), in)); got != "Clue" {
			t.Errorf("%s, switch off: chose %q, want the first option, Clue", tc.name, got)
		}
	}
	// Maître Tree: a creature token on offer, so the bare labels are not read.
	in := window(6, nil, "Maître Tree — create a token?", "Treasure", "Food", "1/1 green Squirrel", "3/3 green Beast")
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Treasure" {
		t.Errorf("Maître Tree at 6 life: chose %q, want the first option kept (Treasure)", got)
	}
}
