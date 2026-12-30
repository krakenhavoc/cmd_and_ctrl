package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// split_keep_price_test.go pins Config.KeepPricesSplitHalves (#8822,
// split_keep_price.go): the keep price of a split card in hand reads the
// half the hand casts soonest, not the joined cost (CR 709.4b).

func splitPriceOff() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.KeepPricesSplitHalves = false
	return heuristic.NewWithConfig(cfg)
}

// commitAftermath is Commit // Memory as printed: Memory is an aftermath
// half (CR 702.127a), cast only from the graveyard. No purpose, so only
// the per-mana price and the distance discount move.
func commitAftermath(id string) protocol.CardView {
	c := twoFaced("split", "{3}{U}{4}{U}{U}", "Instant Sorcery",
		protocol.CardFaceView{Name: "Commit", TypeLine: "Instant", ManaCost: "{3}{U}"},
		protocol.CardFaceView{Name: "Memory", TypeLine: "Sorcery", ManaCost: "{4}{U}{U}",
			OracleText: "Aftermath (Cast this spell only from your graveyard. Then exile it.)\nEach player shuffles their hand and graveyard into their library, then draws seven cards."})
	c.InstanceID, c.Name = id, "Commit // Memory"
	return c
}

// Four sources on the battlefield: Commit's {3}{U} is castable now. The
// joined cost read it as a ten-drop six mana short, worth less than a
// plain three-mana sorcery; its castable half is worth more.
func TestCleanupDiscardPricesTheCastableHalf(t *testing.T) {
	in := ownDiscard(t, 30, 4, commitAftermath(cardID(1)), spell(cardID(2), 0, "Peek Spell", "{2}{U}"))
	wantDiscard(t, in, heuristic.New(), "Peek Spell")
	wantDiscard(t, in, splitPriceOff(), "Commit // Memory")
}

// Two sources: Polluted Cistern's {1}{B} door is castable now, so the Room
// is no seven-drop five mana short beside a two-mana spell that is.
func TestCleanupDiscardPricesTheRoomsCheapDoor(t *testing.T) {
	in := ownDiscard(t, 30, 2, pollutedCistern(cardID(1)), spell(cardID(2), 0, "Small Spell", "{B}"))
	wantDiscard(t, in, heuristic.New(), "Small Spell")
	wantDiscard(t, in, splitPriceOff(), "Polluted Cistern // Dim Oubliette")
}

// The London bottom pick from #8811's Cistern keep, with #8811's no-play
// read off so only the price decides: priced by its {1}{B} door the Room
// stays; priced by its joined cost it is the seven-drop that goes.
func TestOpeningBottomPricesTheRoomsCheapDoor(t *testing.T) {
	hand := cisternHand()
	hand[6] = basic(cardID(7), "Swamp", "{B}")
	hand[5] = typed(cardID(6), "Gray Merchant of Asphodel", "{3}{B}{B}", "Creature — Zombie", 2, 4)
	in := bottomInput(t, hand)
	cfg := heuristic.DefaultConfig()
	cfg.KeepReadsSplitHalves = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in)); got == "bottom Polluted Cistern // Dim Oubliette" {
		t.Fatalf("bottomed the Cistern, priced as a seven-drop though three Swamps cast its door")
	}
	cfg.KeepPricesSplitHalves = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in)); got != "bottom Polluted Cistern // Dim Oubliette" {
		t.Fatalf("with KeepPricesSplitHalves off chose %q; the joined cost bottoms the Room, as before", got)
	}
}
