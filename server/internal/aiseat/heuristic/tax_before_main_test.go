package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// tax_before_main_test.go pins #3615's draw-step tax
// (tax_before_main.go). Arena game seed 1003, table A, turn 9: an
// opponent's Smothering Tithe asked "pay {2}?" in the bot's draw step,
// with four lands untapped and a four-mana creature in hand. The bot
// paid, and the creature waited a turn.

func titheWindow(t *testing.T, untapped int, hand ...protocol.CardView) aiseat.Input {
	t.Helper()
	const choiceID = "choice-tithe"
	tithe := protocol.CardView{InstanceID: cardID(40), Name: "Smothering Tithe", Owner: seatID(1).String(),
		Controller: seatID(1).String(), TypeLine: "Enchantment", ManaCost: "{3}{W}",
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Label: "Treasure unless that player pays {2}",
			Purpose: &protocol.PurposeView{Tokens: 1}}}}
	bf := []protocol.CardView{tithe}
	for i := 0; i < untapped; i++ {
		bf = append(bf, land(cardID(100+i), 0))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1), newSeat(2), newSeat(3)},
		withTurn(9, 0, "draw"), withBattlefield(bf...),
		withChoice(protocol.PendingChoiceView{
			ID: choiceID, Kind: "pay_unless", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(),
			Source: cardID(40), Reason: "Smothering Tithe — pay {2}?", PayCost: "{2}",
		}))
	yes, no := true, false
	return input(0, v,
		choiceMove(t, 0, choiceID, "pay", map[string]any{"apply": yes}),
		choiceMove(t, 0, choiceID, "decline", map[string]any{"apply": no}))
}

func TestTitheInTheDrawStepIsDeclinedWhenItCostsACast(t *testing.T) {
	ogre := creature(cardID(1), 0, "Hill Giant", 4, 4)
	ogre.ManaCost = "{3}{R}"
	in := titheWindow(t, 4, ogre)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "decline" {
		t.Errorf("chose %q, want the mana kept for the four-drop", got)
	}
	off := heuristic.DefaultConfig()
	off.PriceTaxBeforeMain = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "pay" {
		t.Errorf("PriceTaxBeforeMain off chose %q, want the old answer", got)
	}
}

func TestTitheInTheDrawStepIsPaidWithSpareMana(t *testing.T) {
	bear := creature(cardID(1), 0, "Grizzly Bears", 2, 2)
	bear.ManaCost = "{1}{R}"
	in := titheWindow(t, 6, bear)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "pay" {
		t.Errorf("chose %q, want it paid: the Bears still fit", got)
	}
}
