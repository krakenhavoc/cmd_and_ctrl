package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// salvage_doom_return_test.go is data86's Config.SalvageNetsDoomReturn
// (salvage_doom_return.go): a salvage under a removal that gives back as
// much as the salvage does is worth nothing.

// doomReturnTable is data86's seed 8686306, round 10: esper-control (seat 1)
// casts a removal at simic-ramp's (the bot's) Uro, a 6/6, in another
// seat's end step, the bot holding Pongify with mana up. returns is the
// removal's declared return for its pick: Generous Gift's 3/3 Elephant,
// Path to Exile's land, or nothing (Mortify).
func doomReturnTable(t *testing.T, name string, returns *protocol.TargetReturnView) aiseat.Input {
	t.Helper()
	uro := creature(cardID(40), 0, "Uro, Titan of Nature's Wrath", 6, 6)
	uro.ManaCost = "{1}{G}{U}"
	ape := pongify(cardID(2))
	g := spell(cardID(30), 1, name, "{2}{W}")
	g.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}, Targets: &[]protocol.TargetPurposeView{{Slot: 0, Returns: returns}}}
	item := protocol.StackItemView{ID: g.InstanceID, Kind: "spell", Controller: g.Controller, SourceCardID: g.InstanceID,
		Targets: []protocol.TargetRefView{{Kind: "card", ID: uro.InstanceID}}}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(22), withHand(ape)), newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4))},
		withBattlefield(uro, land(cardID(50), 0), land(cardID(51), 0), creature(cardID(60), 2, "Valgavoth, Harrower of Souls", 4, 4, keywords("flying"))),
		withTurn(10, 2, "end"),
		withStack(g), withStackItems(item),
	)
	return input(0, v, passMove(0), castMove(t, 0, ape.InstanceID, "Pongify Uro", cardTarget(uro.InstanceID)))
}

// Generous Gift hands the bot a 3/3 Elephant for Uro. Pongify first
// trades it for a 3/3 Ape and a card: the pass keeps Pongify.
func TestPongifyLeavesASalvageTheRemovalAlreadyRepays(t *testing.T) {
	in := doomReturnTable(t, "Generous Gift", &protocol.TargetReturnView{CreatureTokens: 1, TokenPower: 3, TokenToughness: 3})
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Fatalf("Generous Gift at Uro: the heuristic chose %q, want the pass", got)
	}
	off := withConfig(func(c *heuristic.Config) { c.SalvageNetsDoomReturn = false })
	if got := chose(t, in, decide(t, off, in)); got != "Pongify Uro" {
		t.Errorf("with SalvageNetsDoomReturn off it chose %q, want Pongify at Uro, the miss", got)
	}
}

// Mortify gives nothing back, so #7206's salvage still goes.
func TestPongifyStillSalvagesUnderARemovalThatReturnsNothing(t *testing.T) {
	in := doomReturnTable(t, "Mortify", nil)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pongify Uro" {
		t.Errorf("Mortify at Uro: the heuristic chose %q, want Pongify at its own Uro", got)
	}
}

// Path to Exile's land is worth less than the Ape, so the salvage still
// goes, as Pongify at Solemn Simulacrum under Path did in seed 8686303.
func TestPongifyStillSalvagesUnderPath(t *testing.T) {
	in := doomReturnTable(t, "Path to Exile", &protocol.TargetReturnView{Lands: 1})
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pongify Uro" {
		t.Errorf("Path to Exile at Uro: the heuristic chose %q, want Pongify at its own Uro", got)
	}
}
