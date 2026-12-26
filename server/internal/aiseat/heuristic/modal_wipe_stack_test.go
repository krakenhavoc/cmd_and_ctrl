package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// modal_wipe_stack_test.go — #8390 (bot151, seed 1511004 round 11). A
// modal wipe declares its sweep per bullet, so on the stack the bot reads
// it through the card's modes and StackItemView.Modes. The stack card
// carried no modes until the protocol stamped them, and Heroic
// Intervention stayed in hand under an Austere Command that killed 24
// creatures.

// command is an opponent's Austere Command on the stack as the wire now
// shows it: no card-level purpose, each bullet's sweep on its mode, and
// the item naming the bullets chosen.
func command(controller int, id string, stamped bool, chosen ...int) (protocol.CardView, protocol.StackItemView) {
	c := spell(id, controller, "Austere Command", "{4}{W}{W}")
	c.TypeLine = "Sorcery"
	c.Purpose = nil
	if stamped {
		sweep := func(matches string) *protocol.PurposeView {
			return &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: matches, How: "destroy"}}
		}
		c.Modes = &protocol.ModeSpecView{Prompt: "Choose two", Min: 2, Max: 2, Options: []protocol.ModeOptionView{
			{Label: "Destroy all artifacts.", Purpose: sweep("artifacts")},
			{Label: "Destroy all enchantments.", Purpose: sweep("enchantments")},
			{Label: "Destroy all creatures.", Purpose: sweep("creatures")},
		}}
	}
	return c, protocol.StackItemView{ID: "item-" + id, Kind: "spell", Controller: seatID(controller).String(), SourceCardID: id, Modes: chosen}
}

func modalWipeInput(t *testing.T, stamped bool, chosen ...int) aiseat.Input {
	t.Helper()
	tp := cardID(20)
	board := []protocol.CardView{
		creature(cardID(1), 0, "Dragon", 6, 6),
		creature(cardID(2), 0, "Angel", 4, 4),
	}
	w, item := command(1, cardID(30), stamped, chosen...)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(shield(tp))), newSeat(1), newSeat(2)},
		withBattlefield(append(board, manaLands(3, 0, 100)...)...),
		withStack(w), withStackItems(item),
		withTurn(9, 1, "precombat_main"),
	)
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), castMove(t, 0, tp, "Cast Teferi's Protection"))
}

func TestShieldAnswersAModalWipeOnTheStack(t *testing.T) {
	const cast = "Cast Teferi's Protection"
	in := modalWipeInput(t, false, 0, 2)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Fatalf("with no modes on the stack card chose %q: the test shows nothing", got)
	}
	in = modalWipeInput(t, true, 0, 2)
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != cast || !strings.Contains(d.Reason, "shield") {
		t.Errorf("under Austere Command's creature bullet chose %q (%q), want the shield", got, d.Reason)
	}
	// The bullets it chose touch nothing of the bot's: the shield is kept.
	in = modalWipeInput(t, true, 0, 1)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("under the artifact and enchantment bullets chose %q, want the shield kept", got)
	}
}
