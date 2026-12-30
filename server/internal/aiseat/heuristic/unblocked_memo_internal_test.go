package heuristic

import (
	"math/rand/v2"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// unblocked_memo_internal_test.go pins #10267's unblockedMemo: on random
// boards every unblockedPower answer, asked once or again, is the one
// unblockedPowerNow gives afresh, and an ask naming a card that is not on
// the state's battlefield is not remembered.

var memoKeywords = []string{"trample", "flying", "reach", "first strike", "double strike", "deathtouch", "menace", "lifelink", "indestructible", "vigilance"}

func randomMemoCreature(r *rand.Rand, ctrl string) protocol.CardView {
	c := protocol.CardView{
		InstanceID: uuid.NewString(), Controller: ctrl, Owner: ctrl,
		Name: "Beast", TypeLine: "Creature — Beast",
		Power: r.IntN(7), Toughness: 1 + r.IntN(7),
	}
	for _, k := range memoKeywords {
		if r.IntN(5) == 0 {
			c.Abilities = append(c.Abilities, k)
		}
	}
	return c
}

func randomMemoState(t *testing.T, r *rand.Rand) (*state, string) {
	t.Helper()
	me, opp := uuid.New(), uuid.New()
	var mine []protocol.CardView
	for range 2 + r.IntN(10) {
		mine = append(mine, randomMemoCreature(r, me.String()))
	}
	v := planSeatView(me, mine)
	v.Seats = append(v.Seats, protocol.PlayerView{ID: opp.String(), Life: 1 + r.IntN(40)})
	for range r.IntN(10) {
		v.Battlefield.Cards = append(v.Battlefield.Cards, randomMemoCreature(r, opp.String()))
	}
	st := New().newState(aiseat.Input{Seat: me, View: v})
	if st.crackMemo() == nil {
		t.Fatalf("the state keeps no memory: the test proves nothing")
	}
	return st, opp.String()
}

// pick is a random selection of cards, in a random order.
func pick(r *rand.Rand, cards []*protocol.CardView) []*protocol.CardView {
	var out []*protocol.CardView
	for _, i := range r.Perm(len(cards)) {
		if r.IntN(3) > 0 {
			out = append(out, cards[i])
		}
	}
	return out
}

func TestUnblockedMemoAnswersAsAskedAfresh(t *testing.T) {
	seed := uint64(time.Now().UnixNano())
	t.Logf("seed %d", seed)
	r := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	for board := range 200 {
		st, opp := randomMemoState(t, r)
		var mine, theirs []*protocol.CardView
		for i := range st.view.Battlefield.Cards {
			c := &st.view.Battlefield.Cards[i]
			if c.Controller == st.me {
				mine = append(mine, c)
			} else {
				theirs = append(theirs, c)
			}
		}
		type ask struct{ attackers, blockers []*protocol.CardView }
		var asks []ask
		for range 30 {
			asks = append(asks, ask{pick(r, mine), pick(r, theirs)})
		}
		for round := range 2 {
			for i, a := range asks {
				got := unblockedPower(st, opp, a.attackers, a.blockers)
				want := unblockedPowerNow(st, opp, a.attackers, a.blockers)
				if got != want {
					t.Fatalf("board %d ask %d round %d: remembered %d, afresh %d", board, i, round, got, want)
				}
			}
		}
		if m := st.unblockedMemory(); m == nil || len(m.answers) == 0 {
			t.Fatalf("board %d: nothing was remembered", board)
		}
	}
}

func TestUnblockedMemoSkipsACopiedCard(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	st, opp := randomMemoState(t, r)
	c := &st.view.Battlefield.Cards[0]
	pumped := *c
	pumped.Power += 5
	pumped.Abilities = append(pumped.Abilities[:len(pumped.Abilities):len(pumped.Abilities)], "trample")
	want := unblockedPowerNow(st, opp, []*protocol.CardView{&pumped}, nil)
	if got := unblockedPower(st, opp, []*protocol.CardView{&pumped}, nil); got != want {
		t.Fatalf("a pumped copy: %d, afresh %d", got, want)
	}
	if n := len(st.unblockedMemory().answers); n != 0 {
		t.Errorf("an ask naming a copy was remembered (%d answers)", n)
	}
	// The card itself is remembered, and its answer is its own, not the copy's.
	if got, want := unblockedPower(st, opp, []*protocol.CardView{c}, nil), unblockedPowerNow(st, opp, []*protocol.CardView{c}, nil); got != want {
		t.Errorf("the card: %d, afresh %d", got, want)
	}
	if n := len(st.unblockedMemory().answers); n != 1 {
		t.Errorf("the card's ask: %d answers remembered, want 1", n)
	}
}
