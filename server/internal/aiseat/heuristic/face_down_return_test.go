package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// face_down_return_test.go is #7894's Config.RemovalNetsFaceDown: Reality
// Shift's manifest is a 2/2 its target's controller keeps, so the
// removal is priced net of it, as Rapid Hybridization's 3/3 is
// (net_removal_test.go). judged60's judged-9255e5cd-239-s2: Reality Shift
// at a 1/1 Pteramander on turn 2.

func withoutFaceDownReturns() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.RemovalNetsFaceDown = false
	return heuristic.NewWithConfig(cfg)
}

func TestRealityShiftNetsTheTwoTwoItHandsBack(t *testing.T) {
	shift, small := cardID(1), cardID(2)
	v := newView([]protocol.PlayerView{
		newSeat(0, withHand(removalReturning(shift, "Reality Shift", "{1}{U}", protocol.TargetReturnView{FaceDown: 1}))),
		newSeat(1),
	}, withBattlefield(append(manaLands(2, 0, 100),
		creature(small, 1, "Archivist", 1, 1))...),
		withTurn(4, 0, "precombat_main"))
	atSmall := castMove(t, 0, shift, "Shift the 1/1", cardTarget(small))
	pass := passMove(0)

	on, off := heuristic.New(), withoutFaceDownReturns()
	cfg := on.Config()
	body := cfg.Weights.CreatureValue(&protocol.CardView{Power: 2, Toughness: 2, FaceDown: true, Controller: seatID(1).String()})
	gift := body * cfg.RemovalConfidence * cfg.LeaderBoost

	in := input(0, v, pass, atSmall)
	if got := rankValue(t, off, in, atSmall.Label) - rankValue(t, on, in, atSmall.Label); !nearly(got, gift) {
		t.Errorf("the manifest costs the cast %.3f, want %.3f (a 2/2's body × RemovalConfidence × LeaderBoost)", got, gift)
	}
	if d := decide(t, on, in); in.Moves[d.Index].Label != pass.Label {
		t.Errorf("chose %q, want to hold Reality Shift rather than trade a 1/1 for a 2/2", in.Moves[d.Index].Label)
	}
	if d := decide(t, off, in); in.Moves[d.Index].Label != atSmall.Label {
		t.Errorf("with RemovalNetsFaceDown off chose %q, want the old cast at the 1/1", in.Moves[d.Index].Label)
	}
}
