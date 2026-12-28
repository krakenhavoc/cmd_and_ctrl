package heuristic

import (
	"fmt"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// trigger_order_memo_internal_test.go pins pendingTriggerTraits' memo
// (trig119): a trigger_order prompt over 320 triggers offers 640 orders,
// and reading every trigger's traits afresh for each of them took 16 s a
// decision. The memo answers as an unmemoized read does, and reads afresh
// when the state is priced over another view or seat.

func TestPendingTriggerTraitsMemoAnswersAsARead(t *testing.T) {
	v := protocol.GameView{ID: "g", Turn: protocol.TurnView{Seq: 9, Number: 9, Step: "precombat_main"}}
	v.Seats = []protocol.PlayerView{{ID: seatA.String(), Seat: 0, Life: 40}, {ID: seatB.String(), Seat: 1, Life: 40}}
	texts := [][2]string{
		{"Soul Warden — gain 1 life", "Whenever another creature enters, you gain 1 life."},
		{"Cathars' Crusade — a +1/+1 counter on each creature you control", "Whenever a creature you control enters, put a +1/+1 counter on each creature you control."},
		{"Tatyova — gain 1 life and draw a card (landfall)", "Whenever a land you control enters, you gain 1 life and draw a card."},
	}
	for i := range 30 {
		tx := texts[i%len(texts)]
		v.PendingTriggers = append(v.PendingTriggers, protocol.StackItemView{ID: fmt.Sprintf("t%d", i),
			Kind: "triggered_ability", Controller: seatA.String(), Label: tx[0], AbilityText: tx[1]})
	}
	st := NewWithConfig(DefaultConfig()).newState(aiseat.Input{View: v, Seat: seatA})
	for round := range 2 {
		for i := range 31 { // t30 is not pending
			id := fmt.Sprintf("t%d", i)
			got, gotOK := st.pendingTriggerTraits(id)
			want, wantOK := st.readPendingTriggerTraits(id)
			if got != want || gotOK != wantOK {
				t.Fatalf("round %d, %s: memo %+v %v, read %+v %v", round, id, got, gotOK, want, wantOK)
			}
		}
	}
	// A seat with an empty hand is read afresh: HandEmpty comes from it.
	if st.seat == nil {
		t.Fatal("no seat")
	}
	before, _ := st.pendingTriggerTraits("t2")
	seat := *st.seat
	seat.Hand = protocol.ZoneView{Kind: "hand", Count: 3}
	orig := st.seat
	st.seat = &seat
	after, _ := st.pendingTriggerTraits("t2")
	want, _ := st.readPendingTriggerTraits("t2")
	if after != want {
		t.Errorf("after a seat change the memo answered %+v, a read %+v", after, want)
	}
	if before.HandEmpty == after.HandEmpty {
		t.Errorf("HandEmpty did not follow the seat: %v both times", before.HandEmpty)
	}
	st.seat = orig
	// Another view (a trigger no longer pending) is read afresh too.
	nv := *st.view
	nv.PendingTriggers = nv.PendingTriggers[:1]
	st.view = &nv
	if _, ok := st.pendingTriggerTraits("t2"); ok {
		t.Error("a trigger gone from the view was still read from the memo")
	}
}
