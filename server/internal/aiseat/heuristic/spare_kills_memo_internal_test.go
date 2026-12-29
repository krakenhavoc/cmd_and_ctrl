package heuristic

import (
	"math/rand/v2"
	"slices"
	"testing"
)

// spare_kills_memo_internal_test.go pins #9997's memory of the spare-blocker
// check's kills: it answers exactly as needsSpare asked afresh, and a home
// less one blocker is read once for each kind left.

func TestSpareKillsRememberAsAFreshRead(t *testing.T) {
	spareKillsMemoCheck = true
	defer func() { spareKillsMemoCheck = false }()
	r := rand.New(rand.NewPCG(9997, 3))
	asked, spare, kept := 0, 0, 0
	for board := range 400 {
		p := New()
		p.cfg.CrackBackSpare = true
		st := keepBoard(t, r, p)
		st.myTurn = board%3 != 0
		home := homeBlockers(st)
		for range 10 {
			blockers := someOf(r, home)
			if r.IntN(2) == 0 {
				r.Shuffle(len(blockers), func(i, j int) { blockers[i], blockers[j] = blockers[j], blockers[i] })
			}
			for _, o := range st.opps {
				theirs := st.crackAttackers(o.ID)
				fresh := freshCopy(st)
				want := fresh.needsSpare(p.grownAttackers(fresh, o.ID, theirs), blockers)
				for range 2 {
					if got := p.needsSpareKept(st, o.ID, theirs, blockers); got != want {
						t.Fatalf("board %d: remembered %v, a fresh read %v", board, got, want)
					}
					asked++
				}
				if want {
					spare++
				}
			}
			if a := p.answeredKillers(st, blockers); a != p.answeredKillers(freshCopy(st), blockers) {
				t.Fatalf("board %d: answeredKillers %d, by fresh reads differs", board, a)
			}
		}
		if m := st.crackMemo(); m != nil && m.tapKeeps != nil {
			kept += len(m.tapKeeps.spareKills)
		}
	}
	if spare < 200 || kept == 0 {
		t.Errorf("%d homes need a spare and %d reads kept in %d asks: the boards prove little", spare, kept, asked)
	}
}

// Twenty tokens of three kinds at home against three lethal attackers:
// the home and the home less each kind are four reads, not twenty-one.
func TestEqualBlockersReadTheSpareOnceAKind(t *testing.T) {
	p := New()
	p.cfg.CrackBackSpare = true
	st := wideTapBoard(t, 20, 3)
	for i := range st.view.Battlefield.Cards {
		// Each Dinosaur is held by any one token.
		st.view.Battlefield.Cards[i].Abilities = slices.DeleteFunc(slices.Clone(st.view.Battlefield.Cards[i].Abilities), func(a string) bool { return a == "Trample" })
	}
	ev := *st.myEval
	ev.Life = 2
	st.myEval = &ev
	home := homeBlockers(st)
	o := st.opps[0].ID
	theirs := st.crackAttackers(o)
	if len(theirs) != 3 || len(home) != 20 {
		t.Fatalf("%d attackers against %d at home, want 3 against 20", len(theirs), len(home))
	}
	if p.needsSpareKept(st, o, theirs, home) {
		t.Fatalf("twenty blockers against three attackers need no spare")
	}
	if n := len(st.crackMemory.tapKeeps.spareKills); n != 4 {
		t.Errorf("%d reads for a home of three kinds, want 4", n)
	}
}
