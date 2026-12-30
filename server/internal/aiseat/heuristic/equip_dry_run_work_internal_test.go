package heuristic

import (
	"reflect"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// equip_dry_run_work_internal_test.go pins #10267's meter
// (dryRunAttackMetered, equip_dry_run_cap.go): it counts the estimates a
// dry run's planner makes afresh and changes nothing else, and a run past
// its budget stops, cut.

// raceInput is a board the planner races on: four attackers of mine at a
// seat on 9 behind two blockers, so every declaration asks for estimates.
func raceInput() aiseat.Input {
	me, opp := uuid.New(), uuid.New()
	var mine []protocol.CardView
	for _, pt := range [][2]int{{3, 3}, {4, 2}, {2, 5}, {5, 5}} {
		mine = append(mine, protocol.CardView{Name: "Beast", TypeLine: "Creature — Beast", Power: pt[0], Toughness: pt[1], Abilities: []string{"trample"}})
	}
	v := planSeatView(me, mine)
	v.Seats = append(v.Seats, protocol.PlayerView{ID: opp.String(), Life: 9})
	for _, pt := range [][2]int{{2, 2}, {1, 4}} {
		v.Battlefield.Cards = append(v.Battlefield.Cards, protocol.CardView{
			InstanceID: uuid.NewString(), Controller: opp.String(), Owner: opp.String(),
			Name: "Wall", TypeLine: "Creature — Wall", Power: pt[0], Toughness: pt[1],
		})
	}
	return aiseat.Input{Seat: me, View: v}
}

func TestDryRunMeterOnlyCounts(t *testing.T) {
	in := raceInput()
	p := New()
	st := p.newState(in)
	spare := p.spareMana(st)
	plain := p.dryRunAttack(st, *st.view, spare, nil)
	if len(plain) == 0 {
		t.Fatalf("the planner sends nobody: the board proves nothing")
	}
	sent, work, cut := p.dryRunAttackMetered(st, *st.view, spare, nil, 1<<30)
	if cut || !reflect.DeepEqual(sent, plain) {
		t.Fatalf("metered with room to spare: sent %v (cut %v), unmetered %v", sent, cut, plain)
	}
	if work == 0 {
		t.Fatalf("the metered run counted no estimates on a board it races on")
	}
	again, twice, _ := p.dryRunAttackMetered(st, *st.view, spare, nil, 1<<30)
	if twice != work || !reflect.DeepEqual(again, plain) {
		t.Errorf("a second metered run: %d estimates, %v; the first, %d, %v: the count must be the same each time", twice, again, work, plain)
	}
	if _, w, off := p.dryRunAttackMetered(st, *st.view, spare, nil, 0); off || w != 0 {
		t.Errorf("no budget: work %d, cut %v; want no meter", w, off)
	}
	_, short, cut := p.dryRunAttackMetered(st, *st.view, spare, nil, 1)
	if !cut || short <= 1 {
		t.Errorf("a budget of one estimate: work %d, cut %v; want the run cut", short, cut)
	}
}
