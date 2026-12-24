package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// draw_tax_test.go is Config.PriceDrawTax (#7574, #3615 data56):
// Academy Loremaster's "draw an additional card? (Your spells cost {2}
// more this turn.)".

const loremasterQuestion = "Academy Loremaster — draw an additional card? (Your spells cost {2} more this turn.)"

// loremasterIn is seat 0's own draw step with `board` lands out and
// `hand` in hand, asked by an opponent's Academy Loremaster.
func loremasterIn(t *testing.T, board int, hand ...protocol.CardView) (in struct {
	v     protocol.GameView
	moves []legal.Move
}) {
	t.Helper()
	const id = "loremaster"
	lm := creature(cardID(50), 1, "Academy Loremaster", 2, 3)
	lm.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered",
		Label:   "that player may draw an additional card; if they do, their spells cost {2} more this turn",
		Purpose: &protocol.PurposeView{YesSpellTax: 2}}}
	in.v = newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1)},
		withTurn(3, 0, "draw"), withBattlefield(append(lands(board), lm)...),
		withChoice(protocol.PendingChoiceView{
			ID: id, Kind: "trigger_prompt", Chooser: seatID(0).String(), Count: 1, Source: lm.InstanceID,
			Reason: loremasterQuestion, AcceptDraws: 1,
		}))
	in.moves = []legal.Move{
		choiceMove(t, 0, id, loremasterQuestion+": yes", map[string]any{"apply": true}),
		choiceMove(t, 0, id, loremasterQuestion+": no", map[string]any{"apply": false}),
	}
	return in
}

// fullHand is seven cards on two lands, as data56's seed 7710401 turn 3
// seats held: two-drops it can cast this turn, at {2} more none.
func fullHand() []protocol.CardView {
	h := []protocol.CardView{land(cardID(1), 0)}
	for i := 2; i <= 7; i++ {
		h = append(h, creature(cardID(i), 0, "Bear", 2, 2))
	}
	return h
}

// Seven cards on two lands and a land drop: the two-drop this turn is
// worth more than the eighth card. It declines; off, it draws.
func TestLoremasterDeclinedWhenTheTaxStopsTheTurnsCast(t *testing.T) {
	lm := loremasterIn(t, 2, fullHand()...)
	in := input(0, lm.v, lm.moves...)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != loremasterQuestion+": no" {
		t.Errorf("the heuristic chose %q, want no", got)
	}
	off := withConfig(func(c *heuristic.Config) { c.PriceDrawTax = false })
	if got := chose(t, in, decide(t, off, in)); got != loremasterQuestion+": yes" {
		t.Errorf("with PriceDrawTax off the heuristic chose %q; the test shows nothing", got)
	}
}

// With an empty hand the tax costs nothing this turn: it draws.
func TestLoremasterTakenWithAnEmptyHand(t *testing.T) {
	lm := loremasterIn(t, 4)
	in := input(0, lm.v, lm.moves...)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != loremasterQuestion+": yes" {
		t.Errorf("the heuristic chose %q, want yes", got)
	}
}

// With mana for the casts and the tax both, it draws.
func TestLoremasterTakenWhenTheManaCoversTheTax(t *testing.T) {
	lm := loremasterIn(t, 8, land(cardID(1), 0), creature(cardID(2), 0, "Bear", 2, 2))
	in := input(0, lm.v, lm.moves...)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != loremasterQuestion+": yes" {
		t.Errorf("the heuristic chose %q, want yes", got)
	}
}
