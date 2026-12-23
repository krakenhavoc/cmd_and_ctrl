package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// clash_value_test.go pins Config.PriceClashBottom (#7481): the bot's own
// clash question is a scry of the revealed card.

func noClashBottom() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceClashBottom = false
	return heuristic.NewWithConfig(c)
}

// clashInput is the bot's clash question about rc, asked with reason,
// over ten of its lands and a hand of seven cheap spells.
func clashInput(t *testing.T, rc protocol.RevealedCardView, reason string) aiseat.Input {
	t.Helper()
	var hand []protocol.CardView
	for i, name := range []string{"Aliban's Tower", "Lightning Bolt", "Opt", "Shock", "Brainstorm", "Duress", "Ponder"} {
		hand = append(hand, spell(cardID(200+i), 0, name, "{1}{U}"))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1)},
		withBattlefield(ownIslands(100, 10)...),
		withTurn(14, 0, "precombat_main"),
		func(v *protocol.GameView) {
			v.Reveals = []protocol.RevealView{{Seq: 1, Turn: 14, Seat: 0, Reason: "Clash", From: "library", Cards: []protocol.RevealedCardView{rc}}}
		},
		withChoice(protocol.PendingChoiceView{
			ID: "clash", Kind: "option_pick", Chooser: seatID(0).String(), Reason: reason,
			PickOptions: []protocol.PickOptionView{{Label: "Leave it on top of your library"}, {Label: "Put it on the bottom of your library"}},
		}))
	return input(0, v,
		choiceMove(t, 0, "clash", "top", map[string]any{"option_index": 0}),
		choiceMove(t, 0, "clash", "bottom", map[string]any{"option_index": 1}),
	)
}

// data51's seed 7543050, T14: Sunken Ruins revealed on a ten-land board
// with seven cards in hand goes to the bottom.
func TestClashBottomsALateLand(t *testing.T) {
	rc := protocol.RevealedCardView{Name: "Sunken Ruins", TypeLine: "Land"}
	in := clashInput(t, rc, "Clash — you revealed Sunken Ruins. Where do you put it?")
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "bottom" {
		t.Errorf("the heuristic chose %q, want Sunken Ruins bottomed", got)
	}
	if got := chose(t, in, decide(t, noClashBottom(), in)); got != "top" {
		t.Errorf("with PriceClashBottom off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// A card worth drawing stays on top, also when the question tells the
// bot what the other clasher decided first (CR 701.30c).
func TestClashKeepsACardWorthDrawing(t *testing.T) {
	rc := protocol.RevealedCardView{Name: "Rhystic Study", TypeLine: "Enchantment", ManaCost: "{2}{U}"}
	for _, reason := range []string{
		"Clash — you revealed Rhystic Study. Where do you put it?",
		"Clash — you revealed Rhystic Study. Where do you put it? (Seat1 is putting Forest on the bottom of their library.)",
	} {
		in := clashInput(t, rc, reason)
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != "top" {
			t.Errorf("%q: the heuristic chose %q, want Rhystic Study kept on top", reason, got)
		}
	}
}
