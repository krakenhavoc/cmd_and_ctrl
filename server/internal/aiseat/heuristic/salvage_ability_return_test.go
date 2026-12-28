package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// salvage_ability_return_test.go is #9880's Config.SalvageNetsAbilityReturn
// (salvage_doom_return.go): a salvage under a triggered removal whose row
// gives back as much as the salvage does is worth nothing, as it is under
// a spell (data86).

// mutineerTable is data144's seed 14410703, round 9: seat 3's Amphin
// Mutineer has entered and its trigger targets the bot's commander Gonti
// (5/5) in seat 3's main phase, the bot holding Pongify with mana up.
// returns is the trigger row's declared return for its pick: Amphin
// Mutineer's 4/3 Salamander, or nothing (an Oblivion Ring-like exile).
func mutineerTable(t *testing.T, returns *protocol.TargetReturnView) aiseat.Input {
	t.Helper()
	gonti := creature(cardID(40), 0, "Gonti, Canny Acquisitor", 5, 5)
	gonti.ManaCost = "{2}{U}{B}"
	gonti.IsCommander = true
	ape := pongify(cardID(2))
	const row = "exile up to one target non-Salamander creature; its controller creates a 4/3 blue Salamander Warrior creature token"
	mutineer := creature(cardID(30), 3, "Amphin Mutineer", 3, 3)
	mutineer.ManaCost = "{3}{U}"
	mutineer.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: row,
		Purpose: &protocol.PurposeView{Answers: &[]string{"remove"}, RemovesByExile: true,
			Targets: &[]protocol.TargetPurposeView{{Slot: 0, Returns: returns}}}}}
	item := protocol.StackItemView{ID: "item-" + mutineer.InstanceID, Kind: "triggered", Controller: mutineer.Controller,
		SourceCardID: mutineer.InstanceID, Label: "Amphin Mutineer — " + row,
		Targets: []protocol.TargetRefView{{Kind: "card", ID: gonti.InstanceID}}}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(26), withHand(ape)), newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withLife(9), withHandCount(0))},
		withBattlefield(gonti, mutineer, land(cardID(50), 0), land(cardID(51), 0), creature(cardID(60), 3, "Vampire", 1, 1)),
		withTurn(9, 3, "precombat_main"),
		withStackItems(item),
	)
	return input(0, v, passMove(0), castMove(t, 0, ape.InstanceID, "Pongify Gonti", cardTarget(gonti.InstanceID)))
}

// Amphin Mutineer's trigger hands the bot a 4/3 Salamander for Gonti.
// Pongify first fizzles it and trades the Salamander for a 3/3 Ape and a
// card: the pass keeps Pongify.
func TestPongifyLeavesASalvageTheTriggerAlreadyRepays(t *testing.T) {
	in := mutineerTable(t, &protocol.TargetReturnView{CreatureTokens: 1, TokenPower: 4, TokenToughness: 3})
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Fatalf("Amphin Mutineer's trigger at Gonti: the heuristic chose %q, want the pass", got)
	}
	off := withConfig(func(c *heuristic.Config) { c.SalvageNetsAbilityReturn = false })
	if got := chose(t, in, decide(t, off, in)); got != "Pongify Gonti" {
		t.Errorf("with SalvageNetsAbilityReturn off it chose %q, want Pongify at Gonti, the miss", got)
	}
}

// A triggered exile that gives nothing back leaves #7206's salvage as it
// was: the Ape is all the bot gets.
func TestPongifyStillSalvagesUnderATriggerThatReturnsNothing(t *testing.T) {
	in := mutineerTable(t, nil)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pongify Gonti" {
		t.Errorf("a returnless triggered exile at Gonti: the heuristic chose %q, want Pongify at its own Gonti", got)
	}
}
