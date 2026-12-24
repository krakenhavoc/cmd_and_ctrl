package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// land_fetch_loot_test.go is #7888: Config.LandLootAwaitsFetch, Cultivate
// before Lord Windgrace's +2.

func cultivateCard(id string, purpose *protocol.PurposeView) protocol.CardView {
	return protocol.CardView{InstanceID: id, Name: "Cultivate", Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Sorcery", ManaCost: "{2}{G}", KnownByYou: true, Purpose: purpose}
}

// fetchLootTable is judged-c4cb93d7-1218-s0's shape: Windgrace out,
// eleven lands, no land in hand, and Commander's Sphere and `spell` in
// hand, offered the +2, the Sphere and the spell.
func fetchLootTable(t *testing.T, spell protocol.CardView) aiseat.Input {
	t.Helper()
	w := landLootWindgrace()
	sphere := protocol.CardView{InstanceID: cardID(4), Name: "Commander's Sphere", Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Artifact", ManaCost: "{3}", KnownByYou: true}
	board := append([]protocol.CardView{w}, manaLands(11, 0, 100)...)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(sphere, spell)), newSeat(1)},
		withBattlefield(board...), withTurn(21, 0, "precombat_main"))
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), walkerRow(t, w, 0, 2, windgracePlus),
		castMove(t, 0, sphere.InstanceID, "Cast Commander's Sphere"), castMove(t, 0, spell.InstanceID, "Cast "+spell.Name))
}

func TestCultivateGoesBeforeTheLandLoot(t *testing.T) {
	const cultivate = "Cast Cultivate"
	in := fetchLootTable(t, cultivateCard(cardID(5), &protocol.PurposeView{Lands: 1, Tutors: 1, Answers: &[]string{"value"}}))
	off := heuristic.DefaultConfig()
	off.LandLootAwaitsFetch = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != windgracePlus {
		t.Fatalf("with LandLootAwaitsFetch off the heuristic chose %q, want the +2: the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != cultivate {
		t.Errorf("the heuristic chose %q, want Cultivate first: its land is the +2's discard", got)
	}

	// A spell that searches out no land leaves the +2 first.
	growth := cultivateCard(cardID(5), &protocol.PurposeView{Lands: 1, Answers: &[]string{"value"}})
	growth.Name = "Rampant Growth"
	if in := fetchLootTable(t, growth); chose(t, in, decide(t, heuristic.New(), in)) != windgracePlus {
		t.Errorf("Rampant Growth in hand: the +2 waited, want it first")
	}
	// A land already in hand is land_loot.go's to throw.
	withLand := fetchLootTable(t, cultivateCard(cardID(5), &protocol.PurposeView{Lands: 1, Tutors: 1, Answers: &[]string{"value"}}))
	hand := &withLand.View.Seats[0].Hand
	hand.Cards = append(hand.Cards, land(cardID(3), 0))
	hand.Count = len(hand.Cards)
	if got := chose(t, withLand, decide(t, heuristic.New(), withLand)); got == cultivate {
		t.Errorf("a spare Mountain in hand: Cultivate went first, want the +2 to throw the Mountain")
	}
}
