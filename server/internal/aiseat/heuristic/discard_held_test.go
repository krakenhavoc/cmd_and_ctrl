package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// discard_held_test.go pins Config.DiscardKeepsHeldPick (#7177): Unexpected Windfall does not pitch the Lightning Strike the
// bot holds for an opponent's creature.

func strike(id string) protocol.CardView {
	c := spell(id, 0, "Lightning Strike", "{1}{R}")
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	return c
}

// windfallOverHeldStrike is M1 151013 B turn 5 cut down: the bot's own
// main phase, Windfall and Lightning Strike in hand, and an opposing
// 3/3 the Strike is held for. The only discard Windfall can make is the
// Strike.
func TestRummageKeepsTheHeldRemoval(t *testing.T) {
	windfall, cast := windfallFixture(t)
	st := strike(cardID(2))
	ogre := creature(cardID(900), 1, "Bladegriff Prototype", 3, 3)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(windfall, st)), newSeat(1), newSeat(2)},
		withBattlefield(append([]protocol.CardView{ogre}, manaLands(6, 0, 100)...)...),
		withTurn(5, 0, "precombat_main"))
	v.Turn.PriorityHolder = 0
	held := castMove(t, 0, st.InstanceID, "Cast Lightning Strike at the Prototype", cardTarget(ogre.InstanceID))
	pitch := cast(st.InstanceID)
	in := input(0, v, passMove(0), held, pitch)

	off := heuristic.DefaultConfig()
	off.DiscardKeepsHeldPick = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != pitch.Label {
		t.Fatalf("switch off: chose %q, want Windfall pitching the Strike (the test shows nothing)", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got == pitch.Label {
		t.Fatalf("chose %q (%s); want the held Strike kept", got, d.Reason)
	}
	if !strings.HasPrefix(d.Reason, "hold") {
		t.Errorf("reason %q; want the Strike held for an opponent's turn", d.Reason)
	}
}

// TestRummageStillPitchesADeadCard: with a land to pitch beside the
// Strike, Windfall still goes, discarding the land.
func TestRummageStillPitchesADeadCard(t *testing.T) {
	windfall, cast := windfallFixture(t)
	st := strike(cardID(2))
	mtn := land(cardID(3), 0)
	ogre := creature(cardID(900), 1, "Bladegriff Prototype", 3, 3)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(windfall, st, mtn)), newSeat(1), newSeat(2)},
		withBattlefield(append([]protocol.CardView{ogre}, manaLands(8, 0, 100)...)...),
		withTurn(9, 0, "precombat_main"))
	v.Turn.PriorityHolder = 0
	held := castMove(t, 0, st.InstanceID, "Cast Lightning Strike at the Prototype", cardTarget(ogre.InstanceID))
	in := input(0, v, passMove(0), held, cast(st.InstanceID), cast(mtn.InstanceID))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != cast(mtn.InstanceID).Label {
		t.Fatalf("chose %q; want Windfall pitching the Mountain", got)
	}
}
