package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// salvage_doomed_test.go is #7206's Config.SalvageDoomedOwn
// (net_removal.go): Pongify at the bot's own creature that an opponent's
// removal on the stack already destroys is priced at the Ape it leaves.

func noSalvage() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.SalvageDoomedOwn = false })
}

// pongify is Pongify as the catalog declares it: destroy target
// creature, its controller gets a 3/3 Ape.
func pongify(id string) protocol.CardView {
	c := spell(id, 0, "Pongify", "{U}")
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}, Targets: &[]protocol.TargetPurposeView{{
		Slot: 0, Returns: &protocol.TargetReturnView{CreatureTokens: 1, TokenPower: 3, TokenToughness: 3},
	}}}
	return c
}

// mortifyTable is the instant10 audit's seed 170010, table A, turn 8:
// esper-control (seat 1) casts Mortify at simic-ramp's (the bot's)
// commander Tatyova in its precombat main, the bot at 5 life holding
// Pongify with an Island up. With mortify false the stack is empty.
func mortifyTable(t *testing.T, mortify bool) aiseat.Input {
	return mortifyTableCountered(t, mortify, false)
}

// mortifyTableCountered is mortifyTable with, when countered, seat 2's
// Counterspell on the stack aimed at the Mortify.
func mortifyTableCountered(t *testing.T, mortify, countered bool) aiseat.Input {
	t.Helper()
	tatyova := creature(cardID(40), 0, "Tatyova, Benthic Druid", 3, 3, commander())
	tatyova.ManaCost = "{3}{G}{U}"
	ape := pongify(cardID(2))
	opts := []viewOpt{
		withBattlefield(tatyova, land(cardID(50), 0), creature(cardID(60), 1, "Baleful Strix", 1, 1, keywords("flying", "deathtouch"))),
		withTurn(8, 1, "precombat_main"),
	}
	if mortify {
		m := spell(cardID(30), 1, "Mortify", "{1}{W}{B}")
		m.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
		item := protocol.StackItemView{ID: m.InstanceID, Kind: "spell", Controller: m.Controller, SourceCardID: m.InstanceID,
			Targets: []protocol.TargetRefView{{Kind: "card", ID: tatyova.InstanceID}}}
		stack, items := []protocol.CardView{m}, []protocol.StackItemView{item}
		if countered {
			cs := spell(cardID(31), 2, "Counterspell", "{U}{U}")
			stack = append(stack, cs)
			items = append(items, protocol.StackItemView{ID: cs.InstanceID, Kind: "spell", Controller: cs.Controller, SourceCardID: cs.InstanceID,
				Targets: []protocol.TargetRefView{{Kind: "card", ID: m.InstanceID}}})
		}
		opts = append(opts, withStack(stack...), withStackItems(items...))
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(5), withHand(ape)), newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4))},
		opts...,
	)
	return input(0, v, passMove(0), castMove(t, 0, ape.InstanceID, "Pongify Tatyova", cardTarget(tatyova.InstanceID)))
}

// Mortify takes Tatyova either way: Pongify first leaves a 3/3 Ape and
// Mortify without a target. Priced at the commander's loss, it was −5.05.
func TestPongifySalvagesItsOwnDoomedCommander(t *testing.T) {
	in := mortifyTable(t, true)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pongify Tatyova" {
		t.Fatalf("Mortify at Tatyova: the heuristic chose %q, want Pongify on its own Tatyova", got)
	}
	if got := chose(t, in, decide(t, noSalvage(), in)); got != "Pass priority" {
		t.Errorf("with SalvageDoomedOwn off it chose %q, want the pass that was the miss", got)
	}
}

// With nothing on the stack Tatyova is not lost, and Pongify at it is
// the loss it always was.
func TestPongifyLeavesItsOwnLiveCommander(t *testing.T) {
	in := mortifyTable(t, false)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("no removal on the stack: the heuristic chose %q, want the pass", got)
	}
}

// A Counterspell already aimed at the Mortify (judged-c423cb4b-1455-s0's
// shape): Tatyova is not lost, so Pongify at it is the loss it was.
func TestPongifyLeavesItsCommanderWhenTheRemovalIsCountered(t *testing.T) {
	in := mortifyTableCountered(t, true, true)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("Mortify countered on the stack: the heuristic chose %q, want the pass", got)
	}
}
