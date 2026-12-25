package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

func threeStepsAhead(id string) protocol.CardView {
	c := spell(id, 0, "Three Steps Ahead", "{U}")
	c.TypeLine = "Instant"
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"remove", "makes_blocker"}}
	c.Modes = &protocol.ModeSpecView{Prompt: "Spree", Min: 1, Max: 3, Options: []protocol.ModeOptionView{
		{Label: "Counter target spell.", Cost: "{1}{U}", Purpose: &protocol.PurposeView{Answers: &[]string{"remove"}}},
		{Label: "Create a token that's a copy of target artifact or creature you control.", Cost: "{3}", Purpose: &protocol.PurposeView{Answers: &[]string{"makes_blocker"}, Targets: &[]protocol.TargetPurposeView{{Slot: 0, MakesTokenCopy: true}}}},
		{Label: "Draw two cards, then discard a card.", Cost: "{2}", Purpose: &protocol.PurposeView{Draws: 2, Discards: 1, Answers: &[]string{"value"}}},
	}}
	return c
}

func spreeCast(t *testing.T, id, label string, modes []int, targets ...map[string]string) legal.Move {
	m := castMove(t, 0, id, label)
	p := map[string]any{"instance_id": id, "from_zone": "hand", "modes": modes}
	if len(targets) > 0 {
		p["targets"] = targets
	}
	m.Params = mustJSON(t, p)
	return m
}

// threeStepsTable is bot115's seed 11500105 round 5: the azorius seat's
// own precombat main, with its commander Dragonlord Ojutai, a Fellwar
// Stone and seven lands, and Three Steps Ahead in hand.
func threeStepsTable(t *testing.T, extra ...protocol.CardView) (protocol.GameView, protocol.CardView, protocol.CardView) {
	t.Helper()
	ojutai := creature(cardID(40), 0, "Dragonlord Ojutai", 5, 4, commander(), keywords("flying"))
	ojutai.TypeLine = "Legendary Creature — Elder Dragon"
	stone := spell(cardID(41), 0, "Fellwar Stone", "{2}")
	stone.TypeLine = "Artifact"
	bf := append(manaLands(7, 0, 100), ojutai, stone)
	bf = append(bf, extra...)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(40), withHand(threeStepsAhead(cardID(1)))), newSeat(1, withLife(40)), newSeat(2, withLife(40)), newSeat(3, withLife(40))},
		withBattlefield(bf...), withTurn(5, 0, "precombat_main"))
	return v, ojutai, stone
}

func modeCopiesFlat() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceModeTokenCopies = false
	return heuristic.NewWithConfig(c)
}

// The copy of Ojutai is put into the graveyard by the legend rule, so the
// draw alone is the cast. With the switch off the copy's mode adds
// nothing and costs nothing, so it ties the draw and the first offer, the
// copy at Ojutai as in the trace, is taken.
func TestThreeStepsAheadDoesNotCopyItsOwnLegend(t *testing.T) {
	v, ojutai, stone := threeStepsTable(t)
	moves := []legal.Move{
		passMove(0),
		spreeCast(t, cardID(1), "copy Ojutai and draw", []int{1, 2}, cardTarget(ojutai.InstanceID)),
		spreeCast(t, cardID(1), "draw", []int{2}),
		spreeCast(t, cardID(1), "copy Ojutai", []int{1}, cardTarget(ojutai.InstanceID)),
	}
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 2 {
		t.Errorf("chose move %d (%s), want the draw alone", i, why)
	}
	if i, _ := decideOn(t, modeCopiesFlat(), v, moves...); i != 1 {
		t.Errorf("PriceModeTokenCopies off did not copy Ojutai; the test no longer shows the tie")
	}
	// With the Stone on offer as well, the copy is never Ojutai.
	moves = append(moves, spreeCast(t, cardID(1), "copy the Stone and draw", []int{1, 2}, cardTarget(stone.InstanceID)))
	if i, why := decideOn(t, heuristic.New(), v, moves...); i == 1 || i == 3 {
		t.Errorf("copied its own legend: %s", why)
	}
}

// A guard: a nonlegendary creature worth copying is still the copy, over
// the mana rock and over the draw alone.
func TestThreeStepsAheadStillCopiesABigNonlegendaryCreature(t *testing.T) {
	wurm := creature(cardID(42), 0, "Wurmcoil Engine", 6, 6, keywords("deathtouch", "lifelink"))
	wurm.TypeLine = "Artifact Creature — Phyrexian Wurm"
	v, _, stone := threeStepsTable(t, wurm)
	moves := []legal.Move{
		passMove(0),
		spreeCast(t, cardID(1), "copy the Stone and draw", []int{1, 2}, cardTarget(stone.InstanceID)),
		spreeCast(t, cardID(1), "copy the Wurmcoil and draw", []int{1, 2}, cardTarget(wurm.InstanceID)),
		spreeCast(t, cardID(1), "draw", []int{2}),
	}
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 2 {
		t.Errorf("chose move %d (%s), want the Wurmcoil copied", i, why)
	}
}
