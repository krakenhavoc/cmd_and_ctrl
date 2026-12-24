package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// proliferate_age_test.go is #7629's Config.ProliferateAgesTheirs, from
// judged-299253d8-920-s0: Atraxa's proliferate beside a Mystic Remora.

func TestProliferateAgesAnOpponentsUpkeep(t *testing.T) {
	off := heuristic.DefaultConfig()
	off.ProliferateAgesTheirs = false
	for _, tc := range []struct {
		name       string
		controller int
		counters   map[string]int
		want       int
	}{
		{"an opponent's Remora", 1, map[string]int{"age": 3}, 1},
		{"our own Remora", 0, map[string]int{"age": 3}, 0},
		{"an opponent's Remora with a charge counter too", 1, map[string]int{"age": 3, "charge": 1}, 0},
		{"an opponent's +1/+1 counter", 1, map[string]int{"+1/+1": 1}, 0},
	} {
		walker := creature(cardID(1), 0, "The Eternal Wanderer", 0, 0)
		walker.TypeLine, walker.Counters = "Legendary Planeswalker", map[string]int{"loyalty": 6}
		remora := creature(cardID(2), tc.controller, "Mystic Remora", 0, 0)
		remora.TypeLine, remora.Counters = "Enchantment", tc.counters
		v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
			withBattlefield(walker, remora), withTurn(5, 0, "end"),
			withChoice(protocol.PendingChoiceView{ID: "c1", Kind: "proliferate",
				Options: []protocol.CardView{walker, remora}, ChooseMax: 2, ChooseSuggested: []string{walker.InstanceID}}))
		in := input(0, v,
			choiceMove(t, 0, "c1", "the Wanderer", map[string]any{"card_ids": []string{walker.InstanceID}}),
			choiceMove(t, 0, "c1", "both", map[string]any{"card_ids": []string{walker.InstanceID, remora.InstanceID}}))
		if d := decide(t, heuristic.New(), in); d.Index != tc.want {
			t.Errorf("%s: chose %q", tc.name, chose(t, in, d))
		}
		if d := decide(t, heuristic.NewWithConfig(off), in); d.Index != 0 {
			t.Errorf("%s: with the switch off chose %q, want the engine's suggestion", tc.name, chose(t, in, d))
		}
	}
}
