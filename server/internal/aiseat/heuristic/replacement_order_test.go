package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// replacement_order_test.go pins Config.OrderDamageReplacements (#7460):
// a replacement-order prompt over damage modifiers is answered with the
// order that leaves the least damage.

// replacementOrderInput is a replacement_order prompt over labels, in
// that order, with both orders offered, the listed one first. A move's
// label is its order by option index, "0,1".
func replacementOrderInput(t *testing.T, labels ...string) aiseat.Input {
	t.Helper()
	const choiceID = "choice-replace"
	var opts []protocol.ReplacementOptionView
	for i, l := range labels {
		opts = append(opts, protocol.ReplacementOptionView{ID: cardID(900 + i), Label: l})
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(30)), newSeat(1), newSeat(2), newSeat(3)},
		withTurn(8, 1, "combat_damage"),
		withChoice(protocol.PendingChoiceView{ID: choiceID, Kind: "replacement_order", Chooser: seatID(0).String(),
			Reason: "Order replacement effects", ReplacementOptions: opts}))
	in := input(0, v,
		choiceMove(t, 0, choiceID, "0,1", map[string]any{"order": []string{cardID(900), cardID(901)}}),
		choiceMove(t, 0, choiceID, "1,0", map[string]any{"order": []string{cardID(901), cardID(900)}}))
	return in
}

// #7460, judged44 (judged-6548238f-1413-s1, seed 7502107, round 8): two
// Gisela, Blade of Goldnight; the opponent's doubles the damage to the
// bot, the bot's prevents half of it. Halving first takes 4 of 5, not 5.
func TestReplacementOrderHalvesBeforeDoubling(t *testing.T) {
	in := replacementOrderInput(t,
		"Gisela, Blade of Goldnight — double that damage",
		"Gisela, Blade of Goldnight — prevent half that damage, rounded up")
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "1,0" {
		t.Errorf("chose %q; want the halving first (1,0)", got)
	}
	cfg := heuristic.DefaultConfig()
	cfg.OrderDamageReplacements = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in)); got != "0,1" {
		t.Errorf("switch off: chose %q; the test no longer shows the difference", got)
	}
}

// A prevention shield goes before a doubling:
// prevent 3 before doubling leaves 2·(x−3), after leaves 2x−3.
func TestReplacementOrderPreventsBeforeDoubling(t *testing.T) {
	in := replacementOrderInput(t,
		"Furnace of Rath: double the damage",
		"Healing Salve — prevent the next 3 damage")
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "1,0" {
		t.Errorf("chose %q; want the prevention first (1,0)", got)
	}
}

// An option the reader does not know keeps the listed order.
func TestReplacementOrderKeepsTheListedOrderForOtherEffects(t *testing.T) {
	in := replacementOrderInput(t,
		"Rest in Peace — exile it instead",
		"Gisela, Blade of Goldnight — prevent half that damage, rounded up")
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "0,1" {
		t.Errorf("chose %q; want the listed order", got)
	}
}
