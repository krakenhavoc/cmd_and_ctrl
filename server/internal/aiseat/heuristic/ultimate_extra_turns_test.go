package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ultimate_extra_turns_test.go is #9672: a loyalty ultimate that takes
// extra turns is priced by the turns it declares (Weights.Turn, ADR 0188
// Decision 10), so the bot takes it once it can. Teferi, Master of Time
// declared none and sat at 17 to 21 loyalty (judged119, seed 11910123).

const (
	lootRow  = "+1: Draw a card, then discard a card."
	turnsRow = "−10: Take two extra turns after this one."
)

func extraTurnsWalkerBoard(t *testing.T, turns int) (in aiseat.Input, w protocol.CardView) {
	t.Helper()
	w = walker(cardID(1), 17,
		protocol.ActivatedAbilityView{Index: 0, Ref: "own:0", Label: lootRow, LoyaltyCost: loyaltyp(1),
			Purpose: &protocol.PurposeView{Answers: &[]string{"value"}, Draws: 1, Discards: 1}},
		protocol.ActivatedAbilityView{Index: 1, Ref: "own:1", Label: turnsRow, LoyaltyCost: loyaltyp(-10),
			Purpose: &protocol.PurposeView{Answers: &[]string{"value"}, ExtraTurns: turns}})
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(append([]protocol.CardView{w}, manaLands(6, 0, 100)...)...), withTurn(14, 0, "precombat_main"))
	return input(0, v, passMove(0),
		loyaltyMove(t, w, 0, 1, lootRow),
		loyaltyMove(t, w, 1, -10, turnsRow)), w
}

func TestTeferiTakesItsTwoExtraTurns(t *testing.T) {
	in, _ := extraTurnsWalkerBoard(t, 2)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != turnsRow {
		t.Errorf("at 17 loyalty the heuristic chose %q, want the two extra turns", got)
	}
	// Undeclared, as the row was before #9672: the −10 buys nothing.
	in, _ = extraTurnsWalkerBoard(t, 0)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == turnsRow {
		t.Error("with no turns declared the heuristic still took the −10; the test no longer shows the difference")
	}
}
