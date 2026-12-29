package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// mulligan_mid_cast_test.go is Config.KeepMidNeedsCast (#9929): bot298's
// audit kept three- and four-land hands on the free mulligan that cast
// nothing before turn five.

func keepMidOff() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.KeepMidNeedsCast = false
	return heuristic.NewWithConfig(cfg)
}

func blackSpell(id, name, cost string) protocol.CardView {
	return creature(id, 0, name, 2, 2, withCost(cost))
}

// squirreledHand is seed 298002, seat 1 (blc-squirreled-away): four
// Forests, two black spells and a six-drop.
func squirreledHand() []protocol.CardView {
	return append(forests(4, 1),
		blackSpell(cardID(5), "Nested Shambler", "{B}"),
		blackSpell(cardID(6), "Plaguecrafter", "{2}{B}"),
		creature(cardID(7), 0, "Kodama of the East Tree", 6, 6, withCost("{4}{G}{G}")))
}

// stompyHand is seed 305003, seat 3 (mono-green-stompy): four Forests,
// two five-drops and Ghalta.
func stompyHand() []protocol.CardView {
	return append(forests(4, 1),
		creature(cardID(5), 0, "Kalonian Hydra", 4, 4, withCost("{3}{G}{G}")),
		creature(cardID(6), 0, "Verdurous Gearhulk", 4, 4, withCost("{3}{G}{G}")),
		creature(cardID(7), 0, "Ghalta, Primal Hunger", 12, 12, withCost("{10}{G}{G}")))
}

func TestMulliganShipsMidLandHandsWithNothingByTurnFour(t *testing.T) {
	threeLands := stompyHand()
	threeLands[3] = creature(cardID(4), 0, "Old Gnawbone", 7, 7, withCost("{5}{G}{G}"))
	for name, hand := range map[string][]protocol.CardView{
		"four Forests and black spells":       squirreledHand(),
		"four Forests, five-drops and Ghalta": stompyHand(),
		"three Forests and nothing under 5":   threeLands,
	} {
		seat := newSeat(0, withHand(hand...))
		if got := decideMulligan(t, heuristic.New(), seat, 7); got != "Mulligan" {
			t.Errorf("%s: chose %q; the free mulligan is better", name, got)
		}
		if got := decideMulligan(t, keepMidOff(), seat, 7); got != "Keep hand" {
			t.Errorf("%s: KeepMidNeedsCast off chose %q, want the old keep", name, got)
		}
		if got := decideMulligan(t, heuristic.NewWithConfig(heuristic.BaselineConfig()), seat, 7); got != "Keep hand" {
			t.Errorf("%s: baseline chose %q, want the old keep", name, got)
		}
	}
}

func TestMulliganKeepsMidLandHandsWithAPlayByTurnFour(t *testing.T) {
	fourDrop := stompyHand()
	fourDrop[6] = creature(cardID(7), 0, "Curious Altisaur", 3, 4, withCost("{3}{G}"))
	// Three lands may count on their fourth by turn four.
	threeAndFour := append([]protocol.CardView{}, fourDrop...)
	threeAndFour[3] = creature(cardID(4), 0, "Old Gnawbone", 7, 7, withCost("{5}{G}{G}"))
	for name, hand := range map[string][]protocol.CardView{
		"four Forests and a green four-drop":  fourDrop,
		"three Forests and a green four-drop": threeAndFour,
	} {
		if got := decideMulligan(t, heuristic.New(), newSeat(0, withHand(hand...)), 7); got != "Keep hand" {
			t.Errorf("%s: chose %q, want the keep", name, got)
		}
	}
	// A black four-drop beside Forests is no play.
	offColour := squirreledHand()
	offColour[6] = blackSpell(cardID(7), "Sengir Autocrat", "{3}{B}")
	if got := decideMulligan(t, heuristic.New(), newSeat(0, withHand(offColour...)), 7); got != "Mulligan" {
		t.Errorf("four Forests and black spells up to four: chose %q, want the mulligan", got)
	}
}

// A mulligan that costs a card keeps the land-count rule.
func TestMulliganMidLandHandsKeptWhenTheMulliganCostsACard(t *testing.T) {
	seat := newSeat(0, withHand(stompyHand()...))
	seat.MulligansTaken = 1
	if got := decideMulligan(t, heuristic.New(), seat, 6); got != "Keep hand" {
		t.Errorf("chose %q; a mulligan to six is not spent on four lands", got)
	}
}
