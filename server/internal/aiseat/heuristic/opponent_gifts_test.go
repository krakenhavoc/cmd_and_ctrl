package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// opponent_gifts_test.go is #7148's second half: what a trigger gives a
// chosen opponent goes to the seat it helps least.

// giftAtThreat is today's heuristic with the switch off, as the arena's
// `heuristic-giftatthreat` seats it.
func giftAtThreat() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceOpponentGifts = false
	return heuristic.NewWithConfig(cfg)
}

func triggeredRows(c protocol.CardView, labels ...string) protocol.CardView {
	for _, l := range labels {
		c.AbilityRows = append(c.AbilityRows, protocol.AbilityRowView{Kind: "triggered", Label: l})
	}
	return c
}

const bumbleflowerLabel = "target opponent draws a card; a +1/+1 counter on target creature, which gains flying until end of turn; the second time this turn, you draw two cards"

// giftBoard is a "target opponent" pick of source's, with seat 1 the
// clear leader and seat 2 nearly without a board, on active's turn.
func giftBoard(active int, source protocol.CardView, label string, mine ...protocol.CardView) protocol.GameView {
	ch := protocol.PendingChoiceView{ID: "c1", Kind: "pick_target", Source: source.InstanceID, Reason: "target opponent",
		PickTarget: &protocol.LegalTargetsView{}}
	if label != "" {
		ch.SharedTargetKey = "x|triggered|0|" + source.Name + " \u2014 " + label + "|step0"
	}
	board := append([]protocol.CardView{source,
		creature(cardID(20), 1, "Goldspan Dragon", 4, 4), creature(cardID(21), 1, "Wrathful Raptors", 5, 5),
		creature(cardID(22), 2, "Blood Artist", 0, 1)}, mine...)
	return newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(34)), newSeat(2, withLife(40))},
		withBattlefield(board...), withTurn(9, active, "precombat_main"), withChoice(ch))
}

// judged-c2908436-1131-s2: Ms. Bumbleflower's card is not for the leader.
func TestAGiftedCardGoesToTheWeakSeat(t *testing.T) {
	v := giftBoard(0, creature(cardID(2), 0, "Ms. Bumbleflower", 1, 5), bumbleflowerLabel)
	moves := playerPickMoves(t, 1, 2)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 1 {
		t.Fatalf("picked %d (%s), want the seat with only Blood Artist", i, why)
	}
	if i, why := decideOn(t, giftAtThreat(), v, moves...); i != 0 {
		t.Errorf("with the switch off picked %d (%s), want the leader it picked before #7148", i, why)
	}
}

// judged-e0205111-1501-s0: on an opponent's turn the card goes to another
// opponent, who cannot use it yet, and whose draw makes Tataru Taru's
// Treasure.
func TestAGiftedCardMissesThePlayerWhoseTurnItIs(t *testing.T) {
	tataru := triggeredRows(creature(cardID(3), 0, "Tataru Taru", 0, 3),
		"You draw a card and target opponent may draw a card", "Scions' Secretary: create a tapped Treasure token")
	v := giftBoard(2, creature(cardID(2), 0, "Ms. Bumbleflower", 1, 5), bumbleflowerLabel, tataru)
	// Two even opponents, so only the turn tells them apart.
	v.Battlefield.Cards = []protocol.CardView{v.Battlefield.Cards[0], tataru,
		creature(cardID(20), 1, "Bear", 2, 2), creature(cardID(22), 2, "Bear", 2, 2)}
	v.Seats[1].Life, v.Seats[2].Life = 30, 30
	for _, tc := range []struct{ active, want int }{{1, 1}, {2, 0}} {
		v.Turn.ActiveSeat = tc.active
		if i, why := decideOn(t, heuristic.New(), v, playerPickMoves(t, 1, 2)...); i != tc.want {
			t.Errorf("on seat %d's turn picked %d (%s), want %d", tc.active, i, why, tc.want)
		}
	}
}

// judged-c0709acc-1450-s3: Generous Plunderer's Treasure, whose reflexive
// trigger names no row on the prompt, is not for the leader.
func TestGenerousPlunderersTreasureGoesToTheWeakSeat(t *testing.T) {
	plunderer := triggeredRows(creature(cardID(2), 0, "Generous Plunderer", 2, 2),
		"Create a Treasure", "Damage to defending player equal to their artifacts")
	v := giftBoard(0, plunderer, "")
	moves := playerPickMoves(t, 1, 2)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 1 {
		t.Fatalf("picked %d (%s), want the weak seat", i, why)
	}
	if i, why := decideOn(t, giftAtThreat(), v, moves...); i != 0 {
		t.Errorf("with the switch off picked %d (%s), want the leader it picked before #7148", i, why)
	}
}

// A pick that takes something from the opponent as well is no gift, and
// still goes to the threat.
func TestAPickThatAlsoTakesIsNoGift(t *testing.T) {
	for _, label := range []string{
		"target opponent draws a card, then discards two cards",
		"target opponent draws two cards and loses 2 life",
		"target opponent discards a card",
	} {
		v := giftBoard(0, creature(cardID(2), 0, "Test", 1, 5), label)
		if i, why := decideOn(t, heuristic.New(), v, playerPickMoves(t, 1, 2)...); i != 0 {
			t.Errorf("%q: picked %d (%s), want the threat", label, i, why)
		}
	}
}
