package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// copy_value_test.go: #6758 and #6667. Stella Lee's "{T}: Copy target
// instant or sorcery spell you control" priced the bot's own spell as
// countered and was never used (0 of 26 seat-games); Strionic
// Resonator's "{2}, {T}: Copy target triggered ability you control" had
// no price for the ability and was never used (0 of 18).

const (
	stellaCopy    = "Stella Lee, Wild Card: {T}: Copy target instant or sorcery spell you control."
	resonatorCopy = "Strionic Resonator: {2}, {T}: Copy target triggered ability you control"
)

// copiesEntry is a row purpose that copies its pick, or none.
func copiesEntry(declared bool) *protocol.PurposeView {
	if !declared {
		return nil
	}
	return &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Copies: true}}}
}

// copyRow is the activation of row 0 of src at stack pick id.
func copyRow(t *testing.T, src protocol.CardView, label, id string, mana string) legal.Move {
	m := legal.Move{
		Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
		Label: label + " targeting " + id[:8], Source: uuid.MustParse(src.InstanceID),
		Params: mustJSON(t, map[string]any{"source_card_id": src.InstanceID, "ability_index": 0,
			"targets": []map[string]string{cardTarget(id)}}),
	}
	if mana != "" {
		m.Cost = &legal.MoveCost{Mana: mana}
	}
	return m
}

// stellaTable is seat 0 in its main phase with its own Divination (draw
// two) on the stack, Stella Lee untapped, offered her copy.
func stellaTable(t *testing.T, declared bool) aiseat.Input {
	t.Helper()
	stella := creature(cardID(1), 0, "Stella Lee, Wild Card", 2, 4)
	stella.ManaCost = "{1}{U}{R}"
	stella.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Ref: "own:0",
		Label: "{T}: Copy target instant or sorcery spell you control.", TapCost: true, Purpose: copiesEntry(declared)}}
	spell := protocol.CardView{InstanceID: cardID(2), Name: "Divination", Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Sorcery", ManaCost: "{2}{U}", KnownByYou: true,
		Purpose: &protocol.PurposeView{Draws: 2}}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHandCount(3)), newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4))},
		withBattlefield(append([]protocol.CardView{stella}, forests(4, 10)...)...), withStack(spell), withTurn(21, 0, "precombat_main"),
	)
	v.StackItems = []protocol.StackItemView{{ID: "item-divination", Kind: "spell", Controller: seatID(0).String(), Owner: seatID(0).String(), SourceCardID: spell.InstanceID}}
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), copyRow(t, stella, stellaCopy, spell.InstanceID, ""))
}

func TestCopyOfItsOwnSpellIsNotACounter(t *testing.T) {
	in := stellaTable(t, false)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Fatalf("with no copy declared the heuristic chose %q: the test shows nothing", got)
	}
	in = stellaTable(t, true)
	off := heuristic.DefaultConfig()
	off.PriceCopies = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "Pass priority" {
		t.Fatalf("with PriceCopies off the heuristic chose %q: the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == "Pass priority" {
		t.Errorf("a free copy of its own draw-two passed, want Stella's copy")
	}
}

// resonatorTable is seat 0 in its main phase with its own enters trigger
// on the stack, "When Mulldrifter enters, draw two cards." (declared
// draws 2 or nothing), Strionic Resonator and two untapped Forests.
func resonatorTable(t *testing.T, rowPurpose *protocol.PurposeView) aiseat.Input {
	t.Helper()
	res := protocol.CardView{InstanceID: cardID(1), Name: "Strionic Resonator", Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Artifact", ManaCost: "{2}", KnownByYou: true,
		ActivatedAbilities: []protocol.ActivatedAbilityView{{Index: 0, Ref: "own:0",
			Label: "{2}, {T}: Copy target triggered ability you control", TapCost: true, ManaCost: "{2}", Purpose: copiesEntry(true)}}}
	drifter := creature(cardID(2), 0, "Mulldrifter", 2, 2)
	drifter.ManaCost = "{4}{U}"
	drifter.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "When Mulldrifter enters, draw two cards.", Purpose: rowPurpose}}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHandCount(2)), newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4))},
		withBattlefield(append([]protocol.CardView{res, drifter}, forests(2, 10)...)...), withTurn(21, 0, "precombat_main"),
	)
	item := "30000000-0000-0000-0000-000000000001"
	v.StackItems = []protocol.StackItemView{{ID: item, Kind: "triggered", Controller: seatID(0).String(), Owner: seatID(0).String(),
		SourceCardID: drifter.InstanceID, Label: "Mulldrifter — When Mulldrifter enters, draw two cards."}}
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), copyRow(t, res, resonatorCopy, item, "{2}"))
}

func TestCopyOfItsOwnTriggerIsPricedByItsPurpose(t *testing.T) {
	draws := &protocol.PurposeView{Draws: 2}
	off := heuristic.DefaultConfig()
	off.PriceCopies = false
	in := resonatorTable(t, draws)
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "Pass priority" {
		t.Fatalf("with PriceCopies off the heuristic chose %q: the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == "Pass priority" {
		t.Errorf("a copy of its own draw-two trigger for {2} passed, want the Resonator's copy")
	}
	// A row that declares nothing keeps the old price.
	in = resonatorTable(t, nil)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("a copy of a trigger with no declared purpose chose %q, want a pass as before", got)
	}
}
