package heuristic

import (
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// walker_guard_memo_internal_test.go pins #9997's memory of the
// planeswalker guards homeJobs compares: it answers exactly as a fresh
// read, and a home less one of several equal tokens is read once.

// walkerBoard is keepBoard's table with one to three planeswalkers of the
// bot's, some protected from black.
func walkerBoard(t *testing.T, r *rand.Rand, p *Policy) *state {
	t.Helper()
	me := uuid.New()
	var mine []protocol.CardView
	for range 1 + r.IntN(9) {
		mine = append(mine, keepBody(r))
	}
	for range 1 + r.IntN(3) {
		w := protocol.CardView{Name: "Walker", TypeLine: "Legendary Planeswalker — Test", Counters: map[string]int{"loyalty": 1 + r.IntN(7)}}
		if r.IntN(4) == 0 {
			w.Protection = []protocol.ProtectionView{{Kind: "color", Value: "B"}}
		}
		mine = append(mine, w)
	}
	v := planSeatView(me, mine)
	for range 1 + r.IntN(3) {
		opp := uuid.NewString()
		v.Seats = append(v.Seats, protocol.PlayerView{ID: opp, Life: 40})
		for range r.IntN(8) {
			c := keepBody(r)
			c.InstanceID, c.Controller, c.Owner = uuid.NewString(), opp, opp
			v.Battlefield.Cards = append(v.Battlefield.Cards, c)
		}
	}
	return p.newState(aiseat.Input{Seat: me, View: v})
}

func TestWalkerGuardRemembersAsAFreshRead(t *testing.T) {
	walkerGuardMemoCheck = true
	defer func() { walkerGuardMemoCheck = false }()
	r := rand.New(rand.NewPCG(9997, 4))
	asked, priced := 0, 0
	for board := range 400 {
		p := New()
		p.cfg.CrackBackAttackPumps = board%2 == 0
		st := walkerBoard(t, r, p)
		st.myTurn = board%3 != 0
		home := homeBlockers(st)
		for range 10 {
			without := someOf(r, home)
			if r.IntN(2) == 0 {
				r.Shuffle(len(without), func(i, j int) { without[i], without[j] = without[j], without[i] })
			}
			want := p.walkerGuardValue(freshCopy(st), home, without)
			for range 2 {
				if got := p.walkerGuardValue(st, home, without); got != want {
					t.Fatalf("board %d: remembered %v, a fresh read %v", board, got, want)
				}
				asked++
			}
			if want > 0 {
				priced++
			}
		}
	}
	if priced < 300 {
		t.Errorf("%d of %d asks put a price on a planeswalker: the boards prove little", priced, asked)
	}
}

// Twenty tokens of three kinds guard a planeswalker: the home less each
// token is one read for each kind, beside the read with everyone home.
func TestEqualBlockersReadTheWalkerGuardOnceAKind(t *testing.T) {
	p := New()
	st := wideTapBoard(t, 20, 6)
	me := st.view.Seats[0].ID
	v := *st.view
	v.Battlefield.Cards = append(v.Battlefield.Cards, protocol.CardView{
		InstanceID: uuid.NewString(), Controller: me, Owner: me, Name: "Walker",
		TypeLine: "Legendary Planeswalker — Test", Counters: map[string]int{"loyalty": 3},
	})
	st = p.newState(aiseat.Input{Seat: uuid.MustParse(me), View: v})
	home := homeBlockers(st)
	for _, c := range home {
		without := make([]*protocol.CardView, 0, len(home)-1)
		for _, b := range home {
			if b != c {
				without = append(without, b)
			}
		}
		p.walkerGuardValue(st, home, without)
	}
	if n := len(st.crackMemory.walkerGuards); n != 4 {
		t.Errorf("%d reads for a home of three kinds, want 4", n)
	}
}
