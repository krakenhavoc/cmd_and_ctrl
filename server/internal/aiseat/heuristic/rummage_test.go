package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// rummage_test.go is #7074's Config.PriceRummageDraws: Thrilling
// Discovery's "discard two cards to draw three?" credits the three cards.

func noRummageDraws() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceRummageDraws = false
	return heuristic.NewWithConfig(c)
}

// rummageChoice is Thrilling Discovery's prompt over the bot's hand, ten
// lands out, with three answers: nothing, the first two cards, the last
// two.
func rummageChoice(t *testing.T, hand []protocol.CardView) aiseat.Input {
	t.Helper()
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1)},
		withBattlefield(ownIslands(100, 10)...),
		withTurn(13, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: "td", Kind: "choose_cards", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(),
			Reason:  "Thrilling Discovery — discard two cards to draw three?",
			Options: hand, ChooseMax: 2,
		}))
	return input(0, v,
		choiceMove(t, 0, "td", "choose nothing", map[string]any{"card_ids": []string{}}),
		choiceMove(t, 0, "td", "first two", map[string]any{"card_ids": []string{hand[0].InstanceID, hand[1].InstanceID}}),
		choiceMove(t, 0, "td", "last two", map[string]any{"card_ids": []string{hand[len(hand)-2].InstanceID, hand[len(hand)-1].InstanceID}}),
	)
}

func plainsInHand(id string) protocol.CardView {
	return land(id, 0, func(c *protocol.CardView) { c.Name = "Plains"; c.TypeLine = "Basic Land — Plains" })
}

// 56102 A seq 1465, cut down: two late lands beside two creatures. The
// lands go for three fresh cards.
func TestThrillingDiscoveryPitchesTwoWeakCards(t *testing.T) {
	hand := []protocol.CardView{
		creature(cardID(1), 0, "Savvy Trader", 3, 3, func(c *protocol.CardView) { c.ManaCost = "{3}{G}" }),
		creature(cardID(2), 0, "Rumbleweed", 4, 4, func(c *protocol.CardView) { c.ManaCost = "{4}{G}" }),
		plainsInHand(cardID(3)),
		plainsInHand(cardID(4)),
	}
	in := rummageChoice(t, hand)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "last two" {
		t.Errorf("the heuristic chose %q, want the two lands discarded for three cards", got)
	}
	if got := chose(t, in, decide(t, noRummageDraws(), in)); got != "choose nothing" {
		t.Errorf("with PriceRummageDraws off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// A hand of strong cards only is worth more than three unseen ones. The
// cards are blue, as the ten Islands are: a hand two sources short of its
// colour is no strong hand (discard_color_gap.go, #7242).
func TestThrillingDiscoveryKeepsAStrongHand(t *testing.T) {
	big := func(id string, name string) protocol.CardView {
		return creature(id, 0, name, 6, 6, keywords("flying", "trample"), func(c *protocol.CardView) { c.ManaCost = "{4}{U}{U}" })
	}
	hand := []protocol.CardView{big(cardID(1), "Dragon A"), big(cardID(2), "Dragon B"), big(cardID(3), "Dragon C"), big(cardID(4), "Dragon D")}
	in := rummageChoice(t, hand)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "choose nothing" {
		t.Errorf("the heuristic chose %q, want a hand of four 6/6 fliers kept", got)
	}
}
