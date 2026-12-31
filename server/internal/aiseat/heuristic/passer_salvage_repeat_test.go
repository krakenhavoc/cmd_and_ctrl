package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// passerRepeatTable is seed 19910303, round 8, decision seq 1307 (data199):
// the bot holds an opponent's Alexios, which passes on at the next upkeep,
// and has cast Resculpt at it ("Exile target artifact or creature. Its
// controller creates a 4/4 Elemental"). With resculpt the Resculpt is on
// the stack. The bot still holds Stroke of Midnight ("Destroy target
// nonland permanent. Its controller creates a 1/1 Human").
func passerRepeatTable(t *testing.T, resculpt bool) aiseat.Input {
	t.Helper()
	alexios := creature(cardID(1), 0, "Alexios, Deimos of Kosmos", 5, 5, keywords("trample", "haste"))
	alexios.Owner = seatID(2).String()
	alexios.Purpose = &protocol.PurposeView{ControlPassesEachUpkeep: true}
	answers := []string{"remove"}
	stroke := spell(cardID(20), 0, "Stroke of Midnight", "{2}{W}")
	stroke.TypeLine = "Instant"
	stroke.Purpose = &protocol.PurposeView{Answers: &answers, Targets: &[]protocol.TargetPurposeView{{Slot: 0,
		Returns: &protocol.TargetReturnView{CreatureTokens: 1, TokenPower: 1, TokenToughness: 1}}}}
	opts := []viewOpt{withBattlefield(append([]protocol.CardView{alexios}, manaLands(3, 0, 100)...)...), withTurn(8, 0, "precombat_main")}
	if resculpt {
		r := spell(cardID(21), 0, "Resculpt", "{1}{U}")
		r.TypeLine = "Instant"
		r.Purpose = &protocol.PurposeView{RemovesByExile: true, Answers: &answers, Targets: &[]protocol.TargetPurposeView{{Slot: 0,
			Returns: &protocol.TargetReturnView{CreatureTokens: 1, TokenPower: 4, TokenToughness: 4}}}}
		opts = append(opts, withStack(r), withStackItems(protocol.StackItemView{ID: r.InstanceID, Kind: "spell", Controller: r.Controller,
			SourceCardID: r.InstanceID, Targets: []protocol.TargetRefView{{Kind: "card", ID: alexios.InstanceID}}}))
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(37), withHand(stroke)), newSeat(1, withLife(38)), newSeat(2, withLife(21)), newSeat(3, withLife(37))},
		opts...,
	)
	return input(0, v, passMove(0), castMove(t, 0, stroke.InstanceID, "Stroke on Alexios", cardTarget(alexios.InstanceID)))
}

// The bot's Resculpt already exiles the Alexios it would lose at the next
// upkeep, and gives the bot a 4/4. A Stroke of Midnight above it resolves
// first: it spends a card, the Resculpt is countered for no target, and
// the bot gets a 1/1 where it would have had the 4/4.
func TestNoSecondRemovalAboveTheBotsOwnSalvagingRemovalAtItsAlexios(t *testing.T) {
	in := passerRepeatTable(t, true)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Fatalf("own Resculpt at Alexios on the stack: the heuristic chose %q, want the pass", got)
	}
	off := withConfig(func(c *heuristic.Config) { c.DoomReadsOwnPasser = false })
	if got := chose(t, in, decide(t, off, in)); got != "Stroke on Alexios" {
		t.Errorf("with DoomReadsOwnPasser off it chose %q, want Stroke at Alexios, the miss", got)
	}
}

// With nothing on the stack, the Stroke still goes at the Alexios.
func TestStrokeStillTakesTheAlexiosWithNothingOnTheStack(t *testing.T) {
	in := passerRepeatTable(t, false)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Stroke on Alexios" {
		t.Errorf("Alexios passing on: the heuristic chose %q, want Stroke at it", got)
	}
}

// heldPasserTable is the next window of the same game (decision seq 1309):
// seat 1 holds the Alexios (owned by seat 2) and its Resculpt is at it on
// the stack. The bot, seat 0, holds Pongify.
func heldPasserTable(t *testing.T) aiseat.Input {
	t.Helper()
	alexios := creature(cardID(1), 1, "Alexios, Deimos of Kosmos", 5, 5, keywords("trample", "haste"))
	alexios.Owner = seatID(2).String()
	alexios.Purpose = &protocol.PurposeView{ControlPassesEachUpkeep: true}
	answers := []string{"remove"}
	pongify := spell(cardID(20), 0, "Pongify", "{U}")
	pongify.TypeLine = "Instant"
	pongify.Purpose = &protocol.PurposeView{Answers: &answers, Targets: &[]protocol.TargetPurposeView{{Slot: 0,
		Returns: &protocol.TargetReturnView{CreatureTokens: 1, TokenPower: 3, TokenToughness: 3}}}}
	r := spell(cardID(21), 1, "Resculpt", "{1}{U}")
	r.TypeLine = "Instant"
	r.Purpose = &protocol.PurposeView{RemovesByExile: true, Answers: &answers, Targets: &[]protocol.TargetPurposeView{{Slot: 0,
		Returns: &protocol.TargetReturnView{CreatureTokens: 1, TokenPower: 4, TokenToughness: 4}}}}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(21), withHand(pongify)), newSeat(1, withLife(37)), newSeat(2, withLife(38)), newSeat(3, withLife(37))},
		withBattlefield(append([]protocol.CardView{alexios}, manaLands(1, 0, 100)...)...), withTurn(8, 1, "precombat_main"),
		withStack(r), withStackItems(protocol.StackItemView{ID: r.InstanceID, Kind: "spell", Controller: r.Controller,
			SourceCardID: r.InstanceID, Targets: []protocol.TargetRefView{{Kind: "card", ID: alexios.InstanceID}}}),
	)
	return input(0, v, passMove(0), castMove(t, 0, pongify.InstanceID, "Pongify on Alexios", cardTarget(alexios.InstanceID)))
}

// The holder's own Resculpt already exiles the Alexios; a Pongify above it
// only spends a card and hands the holder a 3/3 besides.
func TestNoRemovalAboveTheHoldersOwnRemovalAtItsAlexios(t *testing.T) {
	in := heldPasserTable(t)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Fatalf("holder's Resculpt at Alexios on the stack: the heuristic chose %q, want the pass", got)
	}
	off := withConfig(func(c *heuristic.Config) { c.DoomReadsOwnPasser = false })
	if got := chose(t, in, decide(t, off, in)); got != "Pongify on Alexios" {
		t.Errorf("with DoomReadsOwnPasser off it chose %q, want Pongify at Alexios, the miss", got)
	}
}
