package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// mulligan_split_test.go pins Config.KeepReadsSplitHalves (#8811,
// mulligan_split.go): an opening hand reads a split card by the halves it
// can be cast as from hand, not by its joined cost.

// pollutedCistern is the Room as the wire shows it in hand: both doors'
// costs joined at the top (CR 709.4b), each door a face.
func pollutedCistern(id string) protocol.CardView {
	c := twoFaced("split", "{1}{B}{4}{B}", "Enchantment — Room",
		protocol.CardFaceView{Name: "Polluted Cistern", TypeLine: "Enchantment — Room", ManaCost: "{1}{B}"},
		protocol.CardFaceView{Name: "Dim Oubliette", TypeLine: "Enchantment — Room", ManaCost: "{4}{B}"})
	c.InstanceID, c.Name = id, "Polluted Cistern // Dim Oubliette"
	return c
}

// cisternHand is two Swamps, the Cistern and four black spells of five
// mana or more: the Cistern's {1}{B} door is its only play off two lands.
func cisternHand() []protocol.CardView {
	return []protocol.CardView{
		basic(cardID(1), "Swamp", "{B}"),
		basic(cardID(2), "Swamp", "{B}"),
		pollutedCistern(cardID(3)),
		typed(cardID(4), "Butcher of Malakir", "{5}{B}{B}", "Creature — Vampire Warrior", 5, 4),
		typed(cardID(5), "Massacre Wurm", "{3}{B}{B}{B}", "Creature — Phyrexian Wurm", 6, 5),
		spell(cardID(6), 0, "Lamentation", "{5}{B}"),
		typed(cardID(7), "Overseer of the Damned", "{5}{B}{B}", "Creature — Demon", 5, 5),
	}
}

func TestMulliganKeepsTwoLandsBesideARoomTheyCast(t *testing.T) {
	seat := newSeat(0, withHand(cisternHand()...))
	if got := decideMulligan(t, heuristic.New(), seat, 7); got != "Keep hand" {
		t.Fatalf("chose %q on two Swamps and Polluted Cistern: the {1}{B} door is a two-drop", got)
	}
	cfg := heuristic.DefaultConfig()
	cfg.KeepReadsSplitHalves = false
	if got := decideMulligan(t, heuristic.NewWithConfig(cfg), seat, 7); got != "Mulligan" {
		t.Fatalf("with KeepReadsSplitHalves off chose %q; the Room read as a seven-drop, as before", got)
	}
}

func TestMulliganReadsEitherHalfOfASplitCard(t *testing.T) {
	// An Island beside Swamps: Commit's {3}{U} is castable once two more
	// lands come, though the joined {3}{U}{4}{U}{U} asks for three blue.
	hand := cisternHand()
	hand[1] = basic(cardID(2), "Island", "{U}")
	hand[2] = commitMemory()
	hand[2].InstanceID = cardID(3)
	for i := 3; i < len(hand); i++ {
		hand[i].ManaCost = "{4}{G}{G}"
	}
	seat := newSeat(0, withHand(hand...))
	// The mulligan costs a card: only the colour test can ship it.
	if got := decideMulligan(t, heuristic.New(), seat, 6); got != "Keep hand" {
		t.Fatalf("chose %q: Commit is castable with the Island", got)
	}
	cfg := heuristic.DefaultConfig()
	cfg.KeepReadsSplitHalves = false
	if got := decideMulligan(t, heuristic.NewWithConfig(cfg), seat, 6); got != "Mulligan" {
		t.Fatalf("with KeepReadsSplitHalves off chose %q; the joined cost's three blue pips cast nothing, as before", got)
	}
}

func TestMulliganDoesNotCastAnAftermathHalfFromHand(t *testing.T) {
	// Destined // Lead: Lead's {3}{G} is aftermath, cast only from the
	// graveyard (CR 702.127a). Two Forests cast nothing else here.
	destined := twoFaced("split", "{1}{B}{3}{G}", "Instant Sorcery",
		protocol.CardFaceView{Name: "Destined", TypeLine: "Instant", ManaCost: "{1}{B}"},
		protocol.CardFaceView{Name: "Lead", TypeLine: "Sorcery", ManaCost: "{3}{G}",
			OracleText: "Aftermath (Cast this spell only from your graveyard. Then exile it.)\nAll creatures able to block target creature this turn do so."})
	destined.InstanceID, destined.Name = cardID(3), "Destined // Lead"
	hand := cisternHand()
	hand[0] = basic(cardID(1), "Forest", "{G}")
	hand[1] = basic(cardID(2), "Forest", "{G}")
	hand[2] = destined
	if got := decideMulligan(t, heuristic.New(), newSeat(0, withHand(hand...)), 6); got != "Mulligan" {
		t.Fatalf("chose %q on two Forests and black spells: Lead is not cast from hand", got)
	}
}

func TestOpeningBottomKeepsTheRoomItsLandsCast(t *testing.T) {
	// A six-card keep from the Cistern hand plus a Swamp: bottoming the
	// Cistern leaves no play off the kept lands.
	hand := cisternHand()
	hand[6] = basic(cardID(7), "Swamp", "{B}")
	hand[5] = typed(cardID(6), "Gray Merchant of Asphodel", "{3}{B}{B}", "Creature — Zombie", 2, 4)
	in := bottomInput(t, hand)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == "bottom Polluted Cistern // Dim Oubliette" {
		t.Fatalf("bottomed the Cistern, the keep's only play off three lands")
	}
	cfg := heuristic.DefaultConfig()
	cfg.KeepReadsSplitHalves = false
	cfg.KeepPricesSplitHalves = false // #8822 prices the door too
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in)); got != "bottom Polluted Cistern // Dim Oubliette" {
		t.Fatalf("with KeepReadsSplitHalves and KeepPricesSplitHalves off chose %q; the Room read as a seven-drop and went to the bottom, as before", got)
	}
}
