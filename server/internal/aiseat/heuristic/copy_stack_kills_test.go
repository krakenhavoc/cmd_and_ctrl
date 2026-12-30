package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// copy_stack_kills_test.go is #10234's Config.CopySkipsStackKills: a
// copy's pick that the damage already on the stack kills is worth
// nothing, so the copy goes elsewhere.

func noCopySkipsStackKills() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.CopySkipsStackKills = false
	return heuristic.NewWithConfig(c)
}

// Seed 17710302 (data177), T6: the bot's Grapeshot is on the stack at a
// 1-loyalty Elspeth, Sun's Champion, and its storm copy is offered
// Elspeth again, an opponent, and that opponent's 1/1. The original
// already kills Elspeth; re-picking her wastes the copy and counters the
// original for want of a target (CR 608.2b). Off, the copy re-picks her.
func TestAStormCopySkipsAPlaneswalkerItsOriginalKills(t *testing.T) {
	ping := &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Damage: 1}}}
	elspeth := creature(cardID(1), 1, "Elspeth, Sun's Champion", 0, 0, func(c *protocol.CardView) {
		c.TypeLine = "Legendary Planeswalker — Elspeth"
		c.Power, c.Toughness = 0, 0
		c.Counters = map[string]int{"loyalty": 1}
	})
	elf := creature(cardID(2), 1, "Llanowar Elves", 1, 1)
	g0 := stackSpell(cardID(10), 0, "Grapeshot", ping)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(elspeth, elf), withTurn(6, 0, "precombat_main"),
		withStack(g0),
		withStackItems(stackItem(g0.InstanceID, 0, elspeth.InstanceID)),
		withChoice(copyChoice(g0.InstanceID, "Choose new any target for the copy (or re-pick the same)")))
	in := input(0, v,
		choiceMove(t, 0, "copy", "Elspeth", map[string]any{"target": cardTarget(elspeth.InstanceID)}),
		choiceMove(t, 0, "copy", "Elf", map[string]any{"target": cardTarget(elf.InstanceID)}),
		choiceMove(t, 0, "copy", "Opponent", map[string]any{"target": playerTarget(2)}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == "Elspeth" {
		t.Errorf("the heuristic chose %q, want anything but the Elspeth its original already kills", got)
	}
	if got := chose(t, in, decide(t, noCopySkipsStackKills(), in)); got != "Elspeth" {
		t.Errorf("with CopySkipsStackKills off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// A creature the stack's damage already kills is skipped the same way,
// and one it does not kill still takes the copy that finishes it.
func TestAStormCopySkipsACreatureTheStackKills(t *testing.T) {
	ping := &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Damage: 1}}}
	elf := creature(cardID(1), 1, "Llanowar Elves", 1, 1)
	bear := creature(cardID(2), 1, "Grizzly Bears", 2, 2)
	g0 := stackSpell(cardID(10), 0, "Grapeshot", ping)
	g1 := stackSpell(cardID(11), 0, "Grapeshot", ping)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(elf, bear), withTurn(6, 0, "precombat_main"),
		withStack(g0, g1),
		withStackItems(stackItem(g0.InstanceID, 0, elf.InstanceID), stackItem(g1.InstanceID, 0, bear.InstanceID)),
		withChoice(copyChoice(g0.InstanceID, "Choose new any target for the copy (or re-pick the same)")))
	in := input(0, v,
		choiceMove(t, 0, "copy", "Elf", map[string]any{"target": cardTarget(elf.InstanceID)}),
		choiceMove(t, 0, "copy", "Bear", map[string]any{"target": cardTarget(bear.InstanceID)}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Bear" {
		t.Errorf("the heuristic chose %q, want the Bear the copy finishes", got)
	}
}
