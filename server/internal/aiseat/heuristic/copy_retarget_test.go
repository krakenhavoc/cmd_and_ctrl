package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// copy_retarget_test.go is #7099's Config.PriceCopyRetargets: a copy's
// new target is priced by what the copied spell does to it.

func noCopyRetargets() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceCopyRetargets = false
	return heuristic.NewWithConfig(c)
}

func copyChoice(source, reason string) protocol.PendingChoiceView {
	return protocol.PendingChoiceView{
		ID: "copy", Kind: "pick_target", Chooser: seatID(0).String(), Reason: reason,
		Source: source, PickTarget: &protocol.LegalTargetsView{Min: 1, Max: 1},
	}
}

func stackSpell(id string, controller int, name string, purpose *protocol.PurposeView) protocol.CardView {
	c := spell(id, controller, name, "{1}{U}")
	c.TypeLine = "Instant"
	c.Purpose = purpose
	return c
}

func stackItem(id string, controller int, target string) protocol.StackItemView {
	return protocol.StackItemView{
		ID: "item-" + id, Kind: "spell", Controller: seatID(controller).String(), Owner: seatID(controller).String(),
		SourceCardID: id, Targets: []protocol.TargetRefView{{Kind: "card", ID: target}},
	}
}

// judged-3bcf5371-1016-s2: the bot's Tempt with Mayhem copy of Reality
// Shift. The opposing attacker is already exiled by another seat's copy,
// so it is worth nothing, but exiling the bot's own Atraxa is a loss, not
// +OwnPermanentTarget. Off, the copy re-picks Atraxa.
func TestACopyOfRemovalNeverTakesItsOwnPermanent(t *testing.T) {
	exile := &protocol.PurposeView{RemovesByExile: true, Answers: &[]string{"remove"}}
	atraxa := creature(cardID(1), 0, "Atraxa, Praetors' Voice", 4, 4)
	goldspan := creature(cardID(2), 1, "Goldspan Dragon", 4, 4, attacking(0))
	copied := stackSpell(cardID(10), 1, "Reality Shift", exile)
	other := stackSpell(cardID(11), 2, "Reality Shift", exile)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2)},
		withBattlefield(atraxa, goldspan), withTurn(6, 1, "declare_attackers"),
		withStack(copied, other), withStackItems(stackItem(other.InstanceID, 2, goldspan.InstanceID)),
		withChoice(copyChoice(copied.InstanceID, "Choose new target creature for the copy (or re-pick the same)")))
	in := input(0, v,
		choiceMove(t, 0, "copy", "Atraxa", map[string]any{"target": cardTarget(atraxa.InstanceID)}),
		choiceMove(t, 0, "copy", "Goldspan", map[string]any{"target": cardTarget(goldspan.InstanceID)}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Goldspan" {
		t.Errorf("the heuristic chose %q, want the opposing attacker, not its own Atraxa", got)
	}
	if got := chose(t, in, decide(t, noCopyRetargets(), in)); got != "Atraxa" {
		t.Errorf("with PriceCopyRetargets off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// judged-9aa44a66-1373-s0: Grapeshot's copy deals 1. Kiora at 2 loyalty
// with one ping already on the way dies to it; the 7/4 Liberator with two
// pings on the way does not. Off, the copy goes at the Liberator.
func TestAPingCopyGoesWhereTheTotalKills(t *testing.T) {
	ping := &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Damage: 1}}}
	kiora := creature(cardID(1), 1, "Kiora, Behemoth Beckoner", 0, 0, func(c *protocol.CardView) {
		c.TypeLine = "Legendary Planeswalker — Kiora"
		c.Power, c.Toughness = 0, 0
		c.Counters = map[string]int{"loyalty": 2}
	})
	lib := creature(cardID(2), 1, "Liberator, Urza's Battlethopter", 7, 4)
	g0 := stackSpell(cardID(10), 0, "Grapeshot", ping)
	g1 := stackSpell(cardID(11), 0, "Grapeshot", ping)
	g2 := stackSpell(cardID(12), 0, "Grapeshot", ping)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(kiora, lib), withTurn(8, 0, "precombat_main"),
		withStack(g0, g1, g2),
		withStackItems(stackItem(g0.InstanceID, 0, kiora.InstanceID), stackItem(g1.InstanceID, 0, lib.InstanceID), stackItem(g2.InstanceID, 0, lib.InstanceID)),
		withChoice(copyChoice(g0.InstanceID, "Choose new any target for the copy (or re-pick the same)")))
	in := input(0, v,
		choiceMove(t, 0, "copy", "Liberator", map[string]any{"target": cardTarget(lib.InstanceID)}),
		choiceMove(t, 0, "copy", "Kiora", map[string]any{"target": cardTarget(kiora.InstanceID)}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Kiora" {
		t.Errorf("the heuristic chose %q, want Kiora, whom the copy kills", got)
	}
	if got := chose(t, in, decide(t, noCopyRetargets(), in)); got != "Liberator" {
		t.Errorf("with PriceCopyRetargets off the heuristic chose %q; the test no longer shows the difference", got)
	}
}
