package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// hand_swap_test.go covers #7530's Config.PriceHandSwaps (hand_swap.go).

func handSwapBlind() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.PriceHandSwaps = false })
}

// wheelBoard is seat 1 on turn 3 of seat 0, asked Wheel of Potential's
// "exile your hand and draw 3 cards?" holding `hand`.
func wheelBoard(t *testing.T, hand ...protocol.CardView) ([]legal.Move, protocol.GameView) {
	const id = "wheel"
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withHand(hand...))},
		withTurn(3, 0, "precombat_main"), withBattlefield(lands(3)...),
		withChoice(protocol.PendingChoiceView{
			ID: id, Kind: "confirm", Chooser: seatID(1).String(), FromPlayer: seatID(1).String(), Count: 1,
			Reason:      "Wheel of Potential — exile your hand and draw 3 cards?",
			AcceptLabel: "Exile my hand, draw 3", DeclineLabel: "Keep my hand",
			AcceptDraws: 3, AcceptExilesHand: true,
		}))
	yes := choiceMove(t, 1, id, "Exile my hand, draw 3", map[string]any{"apply": true})
	no := choiceMove(t, 1, id, "Keep my hand", map[string]any{"apply": false})
	return []legal.Move{yes, no}, v
}

// data54's 7585500, turn 3: six cards, among them a creature, a land and
// removal, given up for three.
func TestHandSwapKeepsAFullHand(t *testing.T) {
	sage := creature(cardID(11), 1, "Wonderscape Sage", 1, 3)
	sage.ManaCost = "{1}{G}{U}"
	uprising := spellCard(cardID(12), 1, "Garruk's Uprising", "{2}{G}", nil)
	uprising.TypeLine = "Enchantment"
	resculpt := spellCard(cardID(13), 1, "Resculpt", "{1}{U}", nil)
	evolution := spellCard(cardID(14), 1, "Urban Evolution", "{3}{G}{U}", nil)
	evolution.TypeLine = "Sorcery"
	march := spellCard(cardID(15), 1, "March from Velis Vel", "{1}{G}", nil)
	march.TypeLine = "Sorcery"
	forest := land(cardID(16), 1)
	moves, v := wheelBoard(t, sage, uprising, resculpt, evolution, march, forest)
	in := input(1, v, moves...)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Keep my hand" {
		t.Errorf("six cards for three: chose %q, want to keep the hand", got)
	}
	if got := chose(t, in, decide(t, handSwapBlind(), in)); got != "Exile my hand, draw 3" {
		t.Errorf("with PriceHandSwaps off chose %q; the test no longer shows the difference", got)
	}
}

// 7585001, turn 10: an empty hand, or one card, takes the three.
func TestHandSwapTakesTheDrawOverASmallHand(t *testing.T) {
	for _, hand := range [][]protocol.CardView{nil, {spellCard(cardID(11), 1, "Glorious Charge", "{W}", nil)}} {
		moves, v := wheelBoard(t, hand...)
		in := input(1, v, moves...)
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Exile my hand, draw 3" {
			t.Errorf("%d cards for three: chose %q, want the draw", len(hand), got)
		}
	}
}
