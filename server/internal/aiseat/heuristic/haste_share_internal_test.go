package heuristic

import (
	"reflect"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// haste_share_internal_test.go pins #7962's hasteShare: the state decide
// builds reads the dry runs the state Rank built from the same input, and
// a copy, a swapped view, another seat or a moved aggression memory asks
// afresh.

func hasteShareInput() aiseat.Input {
	me, opp := uuid.New(), uuid.New()
	v := planSeatView(me, []protocol.CardView{
		{Name: "Grizzly Bears", TypeLine: "Creature — Bear", Power: 2, Toughness: 2},
		{Name: "Hill Giant", TypeLine: "Creature — Giant", Power: 3, Toughness: 3},
	})
	v.Seats = append(v.Seats, protocol.PlayerView{ID: opp.String(), Life: 40})
	v.Battlefield.Cards = append(v.Battlefield.Cards, protocol.CardView{
		InstanceID: uuid.NewString(), Controller: opp.String(), Owner: opp.String(),
		Name: "Llanowar Elves", TypeLine: "Creature — Elf Druid", Power: 1, Toughness: 1,
	})
	return aiseat.Input{Seat: me, View: v}
}

// sameMap reports whether a and b are one map, not two equal ones.
func sameMap(a, b map[string]string) bool {
	return reflect.ValueOf(a).UnsafePointer() == reflect.ValueOf(b).UnsafePointer()
}

func TestHasteShareCarriesRankRunsToDecide(t *testing.T) {
	in := hasteShareInput()
	p := New()
	p.hasteRuns = &hasteShare{seat: in.Seat}
	ranked := p.newState(in)
	p.shareHasteRuns(ranked, in.Seat)
	decided := p.newState(in)
	p.shareHasteRuns(decided, in.Seat)

	first := p.sharedBase(ranked)
	if len(first) == 0 {
		t.Fatalf("the planner sends nobody: the board proves nothing")
	}
	if got := p.sharedBase(decided); !sameMap(got, first) {
		t.Errorf("decide's state ran its own dry run (%v), not Rank's (%v)", got, first)
	}
	if fresh := p.plannedAttack(decided, *decided.view); !reflect.DeepEqual(fresh, first) {
		t.Errorf("the shared answer %v is not what a fresh dry run says, %v", first, fresh)
	}

	cp := *decided
	if got := p.sharedBase(&cp); sameMap(got, first) {
		t.Errorf("a struct copy of decide's state read the share")
	}
	swapped := *decided.view
	decided.view = &swapped
	if got := p.sharedBase(decided); sameMap(got, first) {
		t.Errorf("a state whose view was swapped read the share")
	}
	decided.view = decided.hasteRunsView

	p.agg.focus = "someone else"
	if got := p.sharedBase(decided); sameMap(got, first) {
		t.Errorf("a moved aggression memory read the share")
	}
	p.agg.focus = ""

	other := New()
	other.hasteRuns = &hasteShare{seat: uuid.New()}
	st := other.newState(in)
	other.shareHasteRuns(st, in.Seat)
	if st.hasteRuns != nil {
		t.Errorf("a share for another seat attached")
	}
}

// DecideTraced answers as Decide does and leaves no share behind.
func TestDecideTracedDropsItsHasteShare(t *testing.T) {
	in := hasteShareInput()
	in.Moves = nil
	p := New()
	_, _, _ = p.DecideTraced(t.Context(), in)
	if p.hasteRuns != nil {
		t.Errorf("DecideTraced left its share on the policy")
	}
}

// sameAggression must read every field of aggression: one added later
// and not compared would let a share outlive the memory it was made with.
func TestSameAggressionReadsEveryField(t *testing.T) {
	if n := reflect.TypeFor[aggression]().NumField(); n != 6 {
		t.Errorf("aggression has %d fields; sameAggression and copyAggression compare 6", n)
	}
}
