package heuristic

import (
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// doomed_memo_internal_test.go pins #10297's memory of doomedAtHome: it
// answers exactly as a fresh read, and a state on a dry run's meter reads
// afresh, counting what it counted before.

// doomedBoard is a table where the bot's home may or may not stop the last
// opponent's swing: the bot on 1-10 life with up to seven creatures, some
// already attacking, and one opponent (two, a board in five) on 1-10 life
// with up to sixteen.
func doomedBoard(t *testing.T, r *rand.Rand) aiseat.Input {
	t.Helper()
	me := uuid.New()
	var mine []protocol.CardView
	for range r.IntN(8) {
		mine = append(mine, keepBody(r))
	}
	v := planSeatView(me, mine)
	v.Seats[0].Life = 1 + r.IntN(10)
	opps := 1
	if r.IntN(5) == 0 {
		opps = 2
	}
	for range opps {
		opp := uuid.NewString()
		v.Seats = append(v.Seats, protocol.PlayerView{ID: opp, Life: 1 + r.IntN(10)})
		for range r.IntN(17) {
			c := keepBody(r)
			c.InstanceID, c.Controller, c.Owner = uuid.NewString(), opp, opp
			v.Battlefield.Cards = append(v.Battlefield.Cards, c)
		}
	}
	for i := range v.Battlefield.Cards {
		c := &v.Battlefield.Cards[i]
		if c.Controller != me.String() {
			continue
		}
		switch r.IntN(4) {
		case 0:
			c.Tapped = true
		case 1:
			c.Tapped, c.AttackingTarget = true, v.Seats[1].ID
		}
	}
	return aiseat.Input{Seat: me, View: v}
}

func TestDoomedAtHomeRemembersAsAFreshRead(t *testing.T) {
	doomedMemoCheck = true
	defer func() { doomedMemoCheck = false }()
	r := rand.New(rand.NewPCG(10297, 1))
	doomed, safe := 0, 0
	for board := range 400 {
		p := New()
		in := doomedBoard(t, r)
		st := p.newState(in)
		st.myTurn = board%3 != 0
		for _, step := range []string{"precombat_main", "declare_attackers"} {
			st.step = step
			want := p.doomedAtHomeNow(freshCopy(st))
			for range 3 {
				if got := p.doomedAtHome(st); got != want {
					t.Fatalf("board %d, %s: remembered %v, a fresh read %v", board, step, got, want)
				}
			}
			if want {
				doomed++
			} else {
				safe++
			}
		}
		if m := st.crackMemory; m == nil || len(m.doomed) == 0 {
			t.Fatalf("board %d: nothing remembered", board)
		}
	}
	if doomed < 100 || safe < 100 {
		t.Errorf("%d doomed and %d safe reads: the boards prove little", doomed, safe)
	}
}

// A state on a dry run's meter remembers nothing, so the run counts the
// block tests and matchings every read makes, as before the memory.
func TestDoomedAtHomeOnAMeterReadsAfresh(t *testing.T) {
	r := rand.New(rand.NewPCG(10297, 2))
	counted := 0
	for board := range 200 {
		p := New()
		in := doomedBoard(t, r)
		metered := func() (*state, *int) {
			st := p.newState(in)
			w := 0
			m := st.crackMemo()
			if m == nil {
				t.Fatalf("board %d: no crack memory", board)
			}
			m.work = &w
			return st, &w
		}
		kept, keptWork := metered()
		fresh, freshWork := metered()
		for range 3 {
			if got, want := p.doomedAtHome(kept), p.doomedAtHomeNow(fresh); got != want {
				t.Fatalf("board %d: metered read %v, fresh %v", board, got, want)
			}
		}
		if *keptWork != *freshWork {
			t.Fatalf("board %d: the meter read %d, %d before the memory", board, *keptWork, *freshWork)
		}
		if len(kept.crackMemory.doomed) != 0 {
			t.Fatalf("board %d: a metered state remembered %d answers", board, len(kept.crackMemory.doomed))
		}
		if *freshWork > 0 {
			counted++
		}
	}
	if counted < 50 {
		t.Errorf("%d of 200 boards counted any work: the boards prove little", counted)
	}
}
