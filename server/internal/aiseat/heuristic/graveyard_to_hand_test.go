package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// graveyard_to_hand_test.go pins #7071's "(or into hand)" item: a
// clause that puts a duplicate of an opponent's graveyard card into the
// bot's hand (TargetPurpose.ToHand, Bind to Secrecy's second mode) is
// priced by what the card is worth in hand, not at the flat price of an
// opponent's graveyard card, so the bot takes the better card. The pick
// is a declared triggered row's, the shape choiceMove builds; a modal
// cast's entry reaches the same pricedTargetsGross.

const slicerRow = "Conjurer — conjure a duplicate of target creature card in an opponent's graveyard into your hand"

// slicerInput: the bot's conjure trigger picks between seat 1's Llanowar
// Elves (listed first) and Lyra Dawnbringer.
func slicerInput(t *testing.T, declared bool) aiseat.Input {
	t.Helper()
	const choiceID = "choice-slicer"
	slicer := creature(cardID(1), 0, "Conjurer", 3, 2)
	slicer.ManaCost = "{2}{G}{G}"
	row := protocol.AbilityRowView{Kind: "triggered", Label: slicerRow}
	if declared {
		row.Purpose = &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, ToHand: true}}}
	}
	slicer.AbilityRows = []protocol.AbilityRowView{row}
	elves := creature(cardID(3), 1, "Llanowar Elves", 1, 1)
	elves.ManaCost = "{G}"
	lyra := creature(cardID(4), 1, "Lyra Dawnbringer", 5, 5, keywords("flying", "first strike", "lifelink"))
	lyra.ManaCost = "{3}{W}{W}"
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withGraveyardCards(elves, lyra)), newSeat(2)},
		withTurn(12, 0, "precombat_main"),
		withBattlefield(append([]protocol.CardView{slicer}, manaLands(5, 0, 100)...)...),
		withChoice(protocol.PendingChoiceView{ID: choiceID, Kind: "pick_target", Chooser: seatID(0).String(),
			Source: slicer.InstanceID, Reason: "target card in an opponent's graveyard",
			SharedTargetKey: "oracle|triggered|0|" + slicerRow + "|step0",
			PickTarget:      &protocol.LegalTargetsView{Min: 1, Max: 1, Cards: []string{elves.InstanceID, lyra.InstanceID}}}))
	return input(0, v, []legal.Move{
		choiceMove(t, 0, choiceID, "Llanowar Elves", map[string]any{"target": map[string]any{"kind": "card", "id": elves.InstanceID}}),
		choiceMove(t, 0, choiceID, "Lyra", map[string]any{"target": map[string]any{"kind": "card", "id": lyra.InstanceID}}),
	}...)
}

func TestToHandPickTakesTheBetterOpposingCard(t *testing.T) {
	off := heuristic.DefaultConfig()
	off.PriceGraveyardToHand = false
	off.PriceReturnedCards = false // #6699 prices the same pick
	for _, tc := range []struct {
		name     string
		declared bool
		cfg      heuristic.Config
		want     string
	}{
		{"declared to hand", true, heuristic.DefaultConfig(), "Lyra"},
		{"PriceGraveyardToHand off: the flat price, first listed", true, off, "Llanowar Elves"},
		{"declaring nothing", false, heuristic.DefaultConfig(), "Llanowar Elves"},
	} {
		in := slicerInput(t, tc.declared)
		if got := chose(t, in, decide(t, heuristic.NewWithConfig(tc.cfg), in)); got != tc.want {
			t.Errorf("%s: chose %q, want %q", tc.name, got, tc.want)
		}
	}
}
