package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// one_shot_exile_test.go: #8839 (data128). Abyssal Lotus, the Nauctis preview
// deck's free artifact, was offered 53 times in 4 Casual games (seeds
// 12811000–003) and never cast: each cast was priced −0.20, the card in
// hand, because its mana ability exiles it rather than sacrificing it and
// it says "Enters tapped.", so #6666's one-shot rule did not read it.

const castLotus = "Cast Abyssal Lotus"

// lotusTable is seat 0 in its main phase with Abyssal Lotus in hand, as
// the decision log shows a hand card: its exile-self mana ability and its
// enters-tapped row.
func lotusTable(t *testing.T) aiseat.Input {
	t.Helper()
	lotus := protocol.CardView{InstanceID: cardID(1), Name: "Abyssal Lotus", Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Artifact", ManaCost: "{0}", KnownByYou: true,
		ManaAbilities: []protocol.ManaAbilityView{{Index: 0, Ref: "own:0",
			Label:   "Descend 8 — {T}, Exile this artifact: Add three mana of any one color. Activate only if there are eight or more permanent cards in your graveyard.",
			TapCost: true, ExileSelf: true, Produced: "{W3|U3|B3|R3|G3}"}},
		AbilityRows: []protocol.AbilityRowView{{Kind: "static", Label: "Enters tapped."}}}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(lotus)), newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4))},
		withBattlefield(forests(3, 10)...), withTurn(9, 0, "precombat_main"),
	)
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), castMove(t, 0, lotus.InstanceID, castLotus))
}

func TestExileSelfOneShotIsNotChargedItsCard(t *testing.T) {
	in := lotusTable(t)
	off := heuristic.DefaultConfig()
	off.PriceExiledOneShots = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got == castLotus {
		t.Fatalf("with PriceExiledOneShots off the heuristic cast Abyssal Lotus: the test shows nothing")
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != castLotus {
		t.Errorf("a free Abyssal Lotus: the heuristic chose %q, want the cast", got)
	}
}

// A static row that does more than enter tapped still keeps the card off
// the one-shot rule: holding it may be worth something.
func TestExileSelfOneShotWithAnotherStaticRowIsCharged(t *testing.T) {
	in := lotusTable(t)
	c := &in.View.Seats[0].Hand.Cards[0]
	c.AbilityRows = append(c.AbilityRows, protocol.AbilityRowView{Kind: "static", Label: "Creatures you control have trample."})
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == castLotus {
		t.Errorf("a Lotus with another static row was read as a one-shot")
	}
}
