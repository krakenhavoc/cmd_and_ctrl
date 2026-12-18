package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// removal_mana_test.go is #6770's Config.HoldRemovalMana: held instant
// removal keeps its mana when that is worth more than what spends it.

func noRemovalMana() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.HoldRemovalMana = false
	return heuristic.NewWithConfig(c)
}

// graspTable is #6770's A 11034 sw window cut down: the bot's own main
// phase on four lands, Infernal Grasp held for Torbran, and a four-mana
// creature that would tap it out.
func graspTable(t *testing.T, dev string, devCost string) aiseat.Input {
	t.Helper()
	torbran := creature(cardID(1), 1, "Torbran", 2, 4)
	grasp := spell(cardID(20), 0, "Infernal Grasp", "{1}{B}")
	grasp.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	body := creature(cardID(21), 0, dev, 2, 2)
	body.ManaCost = devCost
	bf := []protocol.CardView{torbran}
	for i := 0; i < 4; i++ {
		bf = append(bf, manaLand(cardID(100+i), 0, "Swamp", "Basic Land — Swamp", "{B}"))
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(grasp, body)), newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4))},
		withBattlefield(bf...),
		withTurn(7, 0, "precombat_main"),
	)
	return input(0, v, passMove(0),
		castMove(t, 0, cardID(20), "Grasp Torbran", cardTarget(torbran.InstanceID)),
		castMove(t, 0, cardID(21), "Cast "+dev))
}

// The bot tapped out for Falkenrath Noble with Infernal Grasp held for
// Torbran; Torbran then doubled every damage source for two rounds. Now
// the Grasp's mana stays open.
func TestHeldRemovalKeepsItsMana(t *testing.T) {
	in := graspTable(t, "Falkenrath Noble", "{3}{B}")
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("chose %q, want to keep Infernal Grasp's mana open", got)
	}
	if got := chose(t, in, decide(t, noRemovalMana(), in)); got != "Cast Falkenrath Noble" {
		t.Errorf("with HoldRemovalMana off chose %q; the test no longer shows the difference", got)
	}
}

// A two-drop leaves the Grasp's mana open: it is cast.
func TestHeldRemovalLetsDevelopmentThatFits(t *testing.T) {
	in := graspTable(t, "Bear", "{1}{B}")
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Bear" {
		t.Errorf("chose %q, want the two-drop that leaves Infernal Grasp's mana", got)
	}
}
