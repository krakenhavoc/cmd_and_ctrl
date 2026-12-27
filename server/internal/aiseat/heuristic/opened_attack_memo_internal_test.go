package heuristic

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// opened_attack_memo_internal_test.go pins #8623's memory of the attack a
// pick opens: an answer is kept, it is the one a fresh look gives, and a
// state that has moved asks again.

func openedMemoState(t *testing.T) (*Policy, *state, []*protocol.CardView) {
	t.Helper()
	me, opp := uuid.New(), uuid.New()
	v := planSeatView(me, []protocol.CardView{
		{Name: "Grizzly Bears", TypeLine: "Creature — Bear", Power: 2, Toughness: 2},
		{Name: "Hill Giant", TypeLine: "Creature — Giant", Power: 3, Toughness: 3},
	})
	v.Seats = append(v.Seats, protocol.PlayerView{ID: opp.String(), Life: 5})
	wall := protocol.CardView{
		InstanceID: uuid.NewString(), Controller: opp.String(), Owner: opp.String(),
		Name: "Wall of Stone", TypeLine: "Creature — Wall", Power: 4, Toughness: 8,
	}
	v.Battlefield.Cards = append(v.Battlefield.Cards, wall)
	p := New()
	st := p.newState(aiseat.Input{Seat: me, View: v})
	if !st.myTurn || st.step != "precombat_main" {
		t.Fatalf("fixture: my turn %v, step %q", st.myTurn, st.step)
	}
	return p, st, []*protocol.CardView{st.bf[wall.InstanceID]}
}

func TestOpenedAttackIsKept(t *testing.T) {
	p, st, picks := openedMemoState(t)
	for _, over := range []bool{false, true} {
		want := p.openedAttackNow(st, picks, over)
		if want <= 0 {
			t.Fatalf("fixture: removing the only blocker opens %v", want)
		}
		if got := p.openedAttack(st, picks, over); got != want {
			t.Errorf("overElsewhere %v: %v, a fresh look says %v", over, got, want)
		}
		if got := p.openedAttack(st, picks, over); got != want {
			t.Errorf("overElsewhere %v, asked again: %v, want %v", over, got, want)
		}
	}
	m := st.crackMemo()
	if len(m.opened) != 2 {
		t.Errorf("%d answers kept, want one per overElsewhere", len(m.opened))
	}
	if len(m.openedBases) != 1 {
		t.Errorf("%d swings kept, want one for the one opponent", len(m.openedBases))
	}
	for _, e := range m.openedBases {
		if fresh := p.lethalPushAs(st, &e.def, nil); !e.killsDone || e.kills != fresh || e.swing != p.swingAt(st, &e.def) {
			t.Errorf("the kept swing %+v is not a fresh one's (kills %v)", *e, fresh)
		}
	}
}

// What the attack reads and the memory's own inputs do not name either
// keys the answer or stops it being kept.
func TestOpenedAttackAsksAgainWhenTheStateMoves(t *testing.T) {
	for name, move := range map[string]func(p *Policy, st *state){
		"the step":       func(_ *Policy, st *state) { st.step = "begin_combat" },
		"the spare mana": func(_ *Policy, st *state) { st.myMana++ },
		"the bot's life": func(_ *Policy, st *state) { st.myEval.Life-- },
		"the attack offers": func(p *Policy, st *state) {
			p.noteAttackOffers(st, nil)
		},
	} {
		p, st, picks := openedMemoState(t)
		p.openedAttack(st, picks, false)
		move(p, st)
		if m, in := p.openedMemo(st); m != nil {
			for _, e := range m.opened {
				if e.in == in {
					t.Errorf("%s moved and the answer from before is still read", name)
				}
			}
		}
	}
	for name, set := range map[string]func(st *state){
		"a held card is priced":    func(st *state) { st.heldPricing = true },
		"a changed pick is priced": func(st *state) { st.targetsStay = true },
		"after combat is priced":   func(st *state) { st.pricedAfterCombat = true },
		"the end step is priced":   func(st *state) { st.drawAtEndStep = true },
		"a search pick is priced":  func(st *state) { st.searchPicked = []*protocol.CardView{{}} },
		"a creature can't block":   func(st *state) { st.noBlock = map[string]bool{} },
	} {
		p, st, _ := openedMemoState(t)
		set(st)
		if m, _ := p.openedMemo(st); m != nil {
			t.Errorf("the state remembers while %s", name)
		}
	}
}
