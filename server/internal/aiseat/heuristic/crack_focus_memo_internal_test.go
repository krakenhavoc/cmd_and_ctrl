package heuristic

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// crack_focus_memo_internal_test.go pins #9997's memory of the crack-backs
// keepValue compares: it answers exactly as a fresh read, it is asked again
// when what it read moves, and a board of equal tokens is read once a kind.

// freshCopy is st with no memory of its crack-backs, so whatever it is
// asked is read afresh.
func freshCopy(st *state) *state {
	cp := *st
	cp.crackMemory = nil
	return &cp
}

func TestCrackFocusRemembersAsAFreshRead(t *testing.T) {
	r := rand.New(rand.NewPCG(9997, 1))
	asked, read, kept, priced := 0, 0, 0, 0
	answers := map[float64]bool{}
	for board := range 400 {
		p := New()
		p.cfg.CrackBackTrample = board%4 != 0
		p.cfg.CrackBackFocus = true
		st := keepBoard(t, r, p)
		st.myTurn = board%3 != 0
		home := homeBlockers(st)
		for range 25 {
			blockers := someOf(r, home)
			if r.IntN(2) == 0 {
				// The same blockers in another order are another ask of the
				// cost and the same read.
				r.Shuffle(len(blockers), func(i, j int) { blockers[i], blockers[j] = blockers[j], blockers[i] })
			}
			// Some asks leave sure killers out of the expected damage
			// (#9937): a few of the opponents' creatures.
			skip := someSkip(r, st)
			want := p.crackFocusCost(freshCopy(st), blockers, skip)
			for range 2 {
				if got := p.crackFocusCostOf(st, blockers, skip); got != want {
					t.Fatalf("board %d: remembered %v, a fresh read %v", board, got, want)
				}
				asked++
			}
			answers[want] = true
			for _, atk := range someOf(r, home) {
				w := p.keepValue(freshCopy(st), home, atk)
				if got := p.keepValue(st, home, atk); got != w {
					t.Fatalf("board %d: keepValue %v, by fresh reads %v", board, got, w)
				}
				if w > 0 {
					priced++
				}
			}
		}
		if m := st.crackMemo(); m != nil {
			for _, es := range m.focus {
				kept += len(es)
			}
			if m.tapKeeps != nil {
				read += len(m.tapKeeps.focusReads)
			}
		}
	}
	// A cost with sure killers left out reads twice (#9937): with and without them.
	if kept*2 > asked || read > 2*kept {
		t.Errorf("%d costs kept and %d reads for %d asks: the memory is hardly used", kept, read, asked)
	}
	if len(answers) < 200 || priced < 200 {
		t.Errorf("%d different answers and %d attacks with a price: the boards prove little", len(answers), priced)
	}
}

// What a read depends on besides its blockers asks again.
func TestCrackFocusAsksAgainWhenTheStateMoves(t *testing.T) {
	board := func() (*Policy, *state, []*protocol.CardView) {
		p := New()
		p.cfg.CrackBackFocus = true
		st := wideTapBoard(t, 4, 6)
		return p, st, homeBlockers(st)
	}
	for name, move := range map[string]func(st *state){
		"the bot's life":     func(st *state) { ev := *st.myEval; ev.Life -= 30; st.myEval = &ev },
		"the bot's poison":   func(st *state) { s := *st.seat; s.Poison = 9; st.seat = &s },
		"an opponent":        func(st *state) { st.opps = append([]*SeatEval{{ID: "gone"}}, st.opps...) },
		"whose turn it is":   func(st *state) { st.myTurn = !st.myTurn },
		"the board":          func(st *state) { v := *st.view; v.Battlefield.Cards = slices.Clone(v.Battlefield.Cards); st.view = &v },
		"who can block":      func(st *state) { st.noBlock = map[string]bool{} },
		"the attack offers":  func(st *state) { New().noteAttackOffers(st, nil) },
		"the state (a copy)": nil,
	} {
		p, st, home := board()
		p.crackFocusCostOf(st, home, nil)
		m := st.crackMemory
		// A mark on the kept answer shows who reads it.
		const mark = 86.23
		for key := range m.focus {
			m.focus[key][0].cost = mark
		}
		if got := p.crackFocusCostOf(st, home, nil); got != mark {
			t.Fatalf("%s: the answer is not kept on a state that has not moved", name)
		}
		if move == nil {
			cp := *st
			st = &cp
		} else {
			move(st)
		}
		want := p.crackFocusCost(freshCopy(st), home, nil)
		if got := p.crackFocusCostOf(st, home, nil); got != want {
			t.Errorf("%s moved: %v, a fresh read %v", name, got, want)
		}
	}
	// Another policy, and a copy of a blocker, are other questions.
	p, st, home := board()
	p.crackFocusCostOf(st, home, nil)
	other := New()
	other.cfg.CrackBackTrample = false
	other.crackFocusCostOf(st, home, nil)
	grown := slices.Clone(home)
	c := *grown[0]
	c.Power += 5
	grown[0] = &c
	p.crackFocusCostOf(st, grown, nil)
	n := 0
	for _, es := range st.crackMemory.focus {
		n += len(es)
	}
	if n != 3 {
		t.Errorf("%d costs kept for two policies and a grown blocker, want 3", n)
	}
	// And so is the same home with a sure killer left out.
	for i := range st.view.Battlefield.Cards {
		if c := &st.view.Battlefield.Cards[i]; c.Controller != st.me && isCreature(c) {
			skip := map[string]bool{c.InstanceID: true}
			want := p.crackFocusCost(freshCopy(st), home, skip)
			if got := p.crackFocusCostOf(st, home, skip); got != want {
				t.Errorf("with %s left out: %v, a fresh read %v", c.Name, got, want)
			}
			break
		}
	}
	n = 0
	for _, es := range st.crackMemory.focus {
		n += len(es)
	}
	if n != 4 {
		t.Errorf("%d costs kept for two policies, a grown blocker and a skip set, want 4", n)
	}
}

// someSkip is nil, or a few of the opponents' creatures by id.
func someSkip(r *rand.Rand, st *state) map[string]bool {
	if r.IntN(3) != 0 {
		return nil
	}
	skip := map[string]bool{}
	for i := range st.view.Battlefield.Cards {
		if c := &st.view.Battlefield.Cards[i]; c.Controller != st.me && isCreature(c) && r.IntN(3) == 0 {
			skip[c.InstanceID] = true
		}
	}
	return skip
}

// A board of 40 equal tokens: keepValue for each of them reads the
// crack-back twice, with everyone home and with one token gone. (wideTapBoard's
// Vampires lose lifelink here: an attacker that gains life is read on a state
// at that life.)
func TestEqualAttackersReadTheirCrackBackOnce(t *testing.T) {
	p := New()
	p.cfg.CrackBackFocus = true
	st := wideTapBoard(t, 40, 30)
	for i := range st.view.Battlefield.Cards {
		if c := &st.view.Battlefield.Cards[i]; c.Controller == st.me {
			c.Abilities = slices.DeleteFunc(slices.Clone(c.Abilities), func(a string) bool { return a == "Lifelink" })
		}
	}
	home := homeBlockers(st)
	var first float64
	for i, c := range home {
		if c.Name != "Vampire" || len(c.Abilities) != 0 || c.SummoningSick {
			continue
		}
		v := p.keepValue(st, home, c)
		if i > 1 && v != first {
			t.Fatalf("two equal tokens keep %v and %v", first, v)
		}
		first = v
	}
	if k := st.crackMemory.tapKeeps; k == nil || len(k.focusReads) != 2 {
		t.Fatalf("the crack-backs were read as %+v, want 2 reads", k)
	}
}

func TestMayNameExertAgreesWithDecode(t *testing.T) {
	r := rand.New(rand.NewPCG(9997, 2))
	keys := []string{"attacker", "target", "exert", "Exert", "EXERT", "eXeRt", "enlist", `\u0065xert`, "exerted", "xert"}
	vals := []string{"true", "false", `"x"`, "1", "null", `"exert"`}
	exerts := 0
	for range 5000 {
		var b strings.Builder
		b.WriteByte('{')
		for i := range r.IntN(5) {
			if i > 0 {
				b.WriteByte(',')
			}
			fmt.Fprintf(&b, `"%s":%s`, keys[r.IntN(len(keys))], vals[r.IntN(len(vals))])
		}
		b.WriteByte('}')
		raw := json.RawMessage(b.String())
		m := legal.Move{Kind: legal.KindAttack, Params: raw}
		want := decode[attackParams](raw).Exert
		if got := exertMove(m); got != want {
			t.Fatalf("%s: exertMove %v, decoded %v", raw, got, want)
		}
		if want {
			exerts++
		}
	}
	for _, ap := range []attackParams{{Attacker: "a", Target: "b"}, {Attacker: "a", Target: "b", Exert: true}, {Attacker: "a", Enlist: "c"}} {
		raw, _ := json.Marshal(ap)
		if got := exertMove(legal.Move{Kind: legal.KindAttack, Params: raw}); got != ap.Exert {
			t.Errorf("%s: exertMove %v", raw, got)
		}
	}
	if exerts < 500 {
		t.Errorf("only %d exerts: the params prove little", exerts)
	}
}
