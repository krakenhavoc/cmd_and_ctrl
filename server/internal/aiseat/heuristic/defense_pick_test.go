package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// defense_pick_test.go is #7553 (Config.PriceDefensePicks): Stalking Leonin
// names the opponent with the most power to attack with.
func TestStalkingLeoninNamesTheBiggestAttacker(t *testing.T) {
	const id = "c-7553"
	choice := func(purpose string) viewOpt {
		return withChoice(protocol.PendingChoiceView{ID: id, Kind: "option_pick", Chooser: seatID(0).String(),
			FromPlayer: seatID(0).String(), Count: 1, ControlPurpose: purpose,
			Reason: "Stalking Leonin — secretly choose an opponent (only you see the answer until you reveal it)",
			PickOptions: []protocol.PickOptionView{
				{Label: "Seat1", Player: seatID(1).String()},
				{Label: "Seat2", Player: seatID(2).String()},
				{Label: "Seat3", Player: seatID(3).String()},
			}})
	}
	flier := creature(cardID(3), 3, "Dragon", 4, 4)
	flier.Abilities = []string{"flying"}
	off := heuristic.DefaultConfig()
	off.PriceDefensePicks = false
	for _, tc := range []struct {
		name    string
		cfg     heuristic.Config
		purpose string
		board   []protocol.CardView
		want    string
	}{
		{"the most power", heuristic.DefaultConfig(), "defense",
			[]protocol.CardView{creature(cardID(1), 1, "Bear", 2, 2), creature(cardID(2), 2, "Ogre", 6, 6)}, "name seat 2"},
		{"level power goes to the evasive one", heuristic.DefaultConfig(), "defense",
			[]protocol.CardView{creature(cardID(2), 2, "Ogre", 4, 4), flier}, "name seat 3"},
		{"no power anywhere: the opponent closest to winning", heuristic.DefaultConfig(), "defense",
			[]protocol.CardView{land(cardID(4), 2), land(cardID(5), 2)}, "name seat 2"},
		{"the switch off names the first", off, "defense",
			[]protocol.CardView{creature(cardID(2), 2, "Ogre", 6, 6)}, "name seat 1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)},
				withBattlefield(tc.board...), choice(tc.purpose))
			in := input(0, v,
				choiceMove(t, 0, id, "name seat 1", map[string]any{"option_index": 0}),
				choiceMove(t, 0, id, "name seat 2", map[string]any{"option_index": 1}),
				choiceMove(t, 0, id, "name seat 3", map[string]any{"option_index": 2}))
			d := decide(t, heuristic.NewWithConfig(tc.cfg), in)
			if got := chose(t, in, d); got != tc.want {
				t.Errorf("chose %q, want %q", got, tc.want)
			}
			// The choice is secret, so what the bot says about it names nobody.
			if tc.cfg.PriceDefensePicks && strings.Contains(d.Reason, "Seat") {
				t.Errorf("the reason %q names the player chosen", d.Reason)
			}
		})
	}
	if heuristic.BaselineConfig().PriceDefensePicks || !heuristic.DefaultConfig().PriceDefensePicks {
		t.Error("want PriceDefensePicks on in DefaultConfig and off in BaselineConfig")
	}
}
