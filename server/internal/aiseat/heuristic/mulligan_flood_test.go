package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// mulligan_flood_test.go is Config.KeepFloodNeedsCast (#7480): bot28's
// opening-hand audit found five lands kept on the free mulligan beside
// two spells the hand could not cast before turn five.

// gnawboneHand is seed 7562003, seat 3 (mono-green-stompy), with `n`
// Forests in place of its five.
func gnawboneHand(n int, extra ...protocol.CardView) []protocol.CardView {
	hand := append(forests(n, 1),
		creature(cardID(8), 0, "Old Gnawbone", 7, 7, withCost("{5}{G}{G}")),
		creature(cardID(9), 0, "Acidic Slime", 2, 2, withCost("{3}{G}{G}")))
	return append(hand, extra...)
}

func keepFloodOff() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.KeepFloodNeedsCast = false
	return heuristic.NewWithConfig(cfg)
}

func TestMulliganShipsFiveLandsWithNothingByTurnFour(t *testing.T) {
	seat := newSeat(0, withHand(gnawboneHand(5)...))
	if got := decideMulligan(t, heuristic.New(), seat, 7); got != "Mulligan" {
		t.Errorf("chose %q on five Forests, a five-drop and a seven-drop; the free mulligan is better", got)
	}
	if got := decideMulligan(t, keepFloodOff(), seat, 7); got != "Keep hand" {
		t.Errorf("KeepFloodNeedsCast off chose %q, want the old keep", got)
	}
}

// Colours count: a four-drop the lands cannot pay for is no cast.
func TestMulliganFiveLandsReadsTheFourDropsColour(t *testing.T) {
	hand := gnawboneHand(5)
	hand[6] = spell(cardID(9), 0, "Wrath of God", "{2}{W}{W}")
	if got := decideMulligan(t, heuristic.New(), newSeat(0, withHand(hand...)), 7); got != "Mulligan" {
		t.Errorf("chose %q on five Forests and a white four-drop", got)
	}
}

func TestMulliganFloodKeeps(t *testing.T) {
	fourDrop := gnawboneHand(5)
	fourDrop[6] = creature(cardID(9), 0, "Curious Altisaur", 3, 4, withCost("{3}{G}"))
	slime := creature(cardID(10), 0, "Greenwarden of Murasa", 5, 4, withCost("{4}{G}{G}"))
	if got := decideMulligan(t, heuristic.New(), newSeat(0, withHand(fourDrop...)), 7); got != "Keep hand" {
		t.Errorf("five lands and a four-drop: chose %q, want the keep", got)
	}
	// Four lands are not the ceiling: KeepFloodNeedsCast leaves them to
	// KeepMidNeedsCast (#9929), so with that off they are kept.
	cfg := heuristic.DefaultConfig()
	cfg.KeepMidNeedsCast = false
	if got := decideMulligan(t, heuristic.NewWithConfig(cfg), newSeat(0, withHand(gnawboneHand(4, slime)...)), 7); got != "Keep hand" {
		t.Errorf("four lands and the same dear spells, KeepMidNeedsCast off: chose %q, want the keep", got)
	}
	// A mulligan that costs a card keeps the land-count rule.
	seat := newSeat(0, withHand(gnawboneHand(5)...))
	seat.MulligansTaken = 1
	if got := decideMulligan(t, heuristic.New(), seat, 6); got != "Keep hand" {
		t.Errorf("chose %q; a mulligan to six is not spent on a hand with its lands", got)
	}
}
