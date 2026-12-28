package aiseat_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #7916 through the production runner: Scroll of Fate's row as the catalog
// declares it, the price that offers it and the pick that answers it. The
// bot gives up the Island it has no more land drop for and keeps its counterspell,
// and manifests nothing when the spell is all it holds. With the switch off
// the row is a flat price, so the bot manifests its only spell.
func TestScrollOfFateManifestsTheSpareCard(t *testing.T) {
	scroll := giftCard("Scroll of Fate", "c15c13d2-8db9-4801-a1f0-f087f2551c92", "Artifact", "{3}")
	island := game.Card{Name: "Island", TypeLine: "Basic Land — Island"}
	s := giftSetup{card: giftCard("Spelljack", "7687b2a7-816d-4416-979b-675e35e235fc", "Instant", "{3}{U}{U}{U}"), land: "Island", lands: 8, board: []game.Card{scroll},
		hand: []game.Card{island, island}}
	off := func(c *heuristic.Config) { c.PriceFaceDownEntries = false }
	if r := giftTurn(t, s); !r.inHand || len(r.entered) != 10 {
		t.Errorf("Spelljack in hand %v, %d Islands on the battlefield; want one played and the other manifested, 10", r.inHand, len(r.entered))
	}
	s.hand = nil
	if r := giftTurn(t, s); !r.inHand {
		t.Error("the bot manifested the only spell it holds")
	}
	if r := giftTurn(t, s, off); r.inHand {
		t.Error("switch off: the spell was held; want it manifested as before (the test shows no difference)")
	}
}
