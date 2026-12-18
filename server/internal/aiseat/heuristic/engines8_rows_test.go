package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// engines8_rows_test.go: one of #6665's never-used rows, Tinybones,
// Bauble Burglar's each-opponent discard (opponent_discard.go).

const tinybonesLabel = "{3}{B}, {T}: Each opponent discards a card. Activate only as a sorcery."

func tinybonesBoard(t *testing.T, oppHand int) aiseat.Input {
	t.Helper()
	tb := creature(cardID(1), 0, "Tinybones, Bauble Burglar", 1, 3)
	tb.ManaCost = "{1}{B}"
	tb.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: tinybonesLabel, TapCost: true, ManaCost: "{3}{B}", SorcerySpeed: true,
		Purpose: &protocol.PurposeView{EachOpponentDiscards: 1}}}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withHandCount(oppHand)), newSeat(2, withHandCount(oppHand)), newSeat(3, withHandCount(oppHand))},
		withBattlefield(append(swamps(5, 40), tb)...), withTurn(6, 0, "postcombat_main"))
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), activateMove(t, 0, cardID(1), "Tinybones, Bauble Burglar: "+tinybonesLabel, nil))
}

// After combat, with three opponents holding cards, Tinybones makes each
// discard; with empty hands it passes; with the switch off it passes.
func TestTinybonesMakesEachOpponentDiscard(t *testing.T) {
	in := tinybonesBoard(t, 4)
	d := decide(t, heuristic.New(), in)
	t.Logf("discard %.2f, chose %q (%s)", rankValue(t, heuristic.New(), in, in.Moves[1].Label), in.Moves[d.Index].Label, d.Reason)
	if d.Index != 1 {
		t.Errorf("opponents with cards: chose %q (%s), want the discard", in.Moves[d.Index].Label, d.Reason)
	}
	cfg := heuristic.DefaultConfig()
	cfg.PriceOpponentDiscards = false
	if d := decide(t, heuristic.NewWithConfig(cfg), in); d.Index != 0 {
		t.Errorf("switch off: chose %q (%s), want a pass", in.Moves[d.Index].Label, d.Reason)
	}
	in = tinybonesBoard(t, 0)
	if d := decide(t, heuristic.New(), in); d.Index != 0 {
		t.Errorf("empty hands: chose %q (%s), want a pass", in.Moves[d.Index].Label, d.Reason)
	}
}
