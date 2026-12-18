package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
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
