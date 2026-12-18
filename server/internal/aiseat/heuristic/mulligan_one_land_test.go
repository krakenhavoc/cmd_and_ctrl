package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// oneLandHand is judged-d9da91c1-6-s2's hand (#6702): one Forest, a
// Llanowar Elves and five spells, seven drawn with one to bottom.
func oneLandHand() []protocol.CardView {
	forest := land(cardID(1), 0)
	forest.Name, forest.TypeLine = "Forest", "Basic Land — Forest"
	forest.ManaAbilities = []protocol.ManaAbilityView{{TapCost: true, Produced: "{G}"}}
	return []protocol.CardView{
		forest,
		llanowarElves(cardID(2), 0),
		spell(cardID(3), 0, "Archdruid's Charm", "{G}{G}{G}"),
		spell(cardID(4), 0, "Garruk's Uprising", "{2}{G}"),
		creature(cardID(5), 0, "Arasta of the Endless Web", 3, 5, withCost("{2}{G}{G}")),
		spell(cardID(6), 0, "Pest Infestation", "{X}{X}{G}"),
		creature(cardID(7), 0, "Voice of Victory", 1, 3, withCost("{1}{W}")),
	}
}

func TestMulliganShipsAOneLandSixToFive(t *testing.T) {
	// Two mulligans taken (the first free), one to bottom: keeping is a
	// six-card hand with one land, and the mulligan leads to five.
	seat := newSeat(0, withHand(oneLandHand()...))
	seat.MulligansTaken = 2
	seat.MulliganBottom = 1
	if got := decideMulligan(t, heuristic.New(), seat, 5); got != "Mulligan" {
		t.Fatalf("chose %q on a one-land six", got)
	}
	cfg := heuristic.DefaultConfig()
	cfg.MulliganOneLandTo = 0
	if got := decideMulligan(t, heuristic.NewWithConfig(cfg), seat, 5); got != "Keep hand" {
		t.Fatalf("with MulliganOneLandTo 0 chose %q; the stops kept it, as before", got)
	}
}

func TestMulliganKeepsAOneLandHandRatherThanGoToFour(t *testing.T) {
	seat := newSeat(0, withHand(oneLandHand()...))
	seat.MulligansTaken = 3
	seat.MulliganBottom = 2
	if got := decideMulligan(t, heuristic.New(), seat, 4); got != "Keep hand" {
		t.Fatalf("chose %q; MulliganOneLandTo 5 stops at five", got)
	}
}
