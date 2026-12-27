package heuristic

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// tap_keep_memo_internal_test.go pins #9254's memory of the crack-backs
// tapKeepExtra compares: it answers exactly as a fresh read, it is asked
// again when what it read moves, and a very wide board is read once for
// each kind of creature tapped, not once for each creature.

// keepBody is a creature drawn from a small set of bodies, so that a board
// holds several of a kind and several kinds that differ in one thing.
func keepBody(r *rand.Rand) protocol.CardView {
	abilities := [][]string{
		nil, nil, nil, {"Flying"}, {"Reach"}, {"Trample"}, {"Menace"}, {"First strike"}, {"Deathtouch"},
		{"Infect"}, {"Trample", "Infect"}, {"Trample", "Deathtouch"}, {"Toxic 2"}, {"Skulk"}, {"Fear"}, {"Shadow"},
	}
	c := protocol.CardView{
		Name: "Body", TypeLine: "Creature — Soldier", Power: r.IntN(4), Toughness: 1 + r.IntN(3),
		Abilities: abilities[r.IntN(len(abilities))],
	}
	switch r.IntN(12) {
	case 0:
		c.Colors = []string{"B"}
	case 1:
		c.TypeLine = "Artifact Creature — Golem"
	case 2:
		c.Restrictions = []string{"cant_block"}
	case 3:
		c.DamageMarked = 1
	case 4:
		c.Protection = []protocol.ProtectionView{{Kind: "color", Value: "B"}}
	case 5:
		c.Power, c.Toughness = 5, 5
	case 6:
		c.CantBlockAttackers = []protocol.AttackerBarView{{Kind: "power_at_most", Amount: 2}}
	}
	return c
}

// keepBoard is a random table: the bot's creatures against one to three
// opponents'.
func keepBoard(t *testing.T, r *rand.Rand, p *Policy) *state {
	t.Helper()
	me := uuid.New()
	var mine []protocol.CardView
	for range 1 + r.IntN(9) {
		mine = append(mine, keepBody(r))
	}
	v := planSeatView(me, mine)
	v.Seats[0].Life, v.Seats[0].Poison = 1+r.IntN(40), r.IntN(9)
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

// someOf is a random part of cards.
func someOf(r *rand.Rand, cards []*protocol.CardView) []*protocol.CardView {
	var out []*protocol.CardView
	for _, c := range cards {
		if r.IntN(3) == 0 {
			out = append(out, c)
		}
	}
	return out
}

func TestTapKeepRemembersAsAFreshRead(t *testing.T) {
	r := rand.New(rand.NewPCG(9254, 1))
	asked, read, priced := 0, 0, 0
	answers := map[tapKeepRead]bool{}
	for board := range 400 {
		p := New()
		// The older reads of the unblocked, too.
		p.cfg.CrackBackTrample = board%4 != 0
		st := keepBoard(t, r, p)
		home := homeBlockers(st)
		var theirs []*protocol.CardView
		for i := range st.view.Battlefield.Cards {
			if c := &st.view.Battlefield.Cards[i]; c.Controller != st.me {
				theirs = append(theirs, c)
			}
		}
		for range 25 {
			var skip map[string]bool
			for _, c := range someOf(r, theirs) {
				if r.IntN(2) == 0 {
					continue
				}
				if skip == nil {
					skip = map[string]bool{}
				}
				skip[c.InstanceID] = r.IntN(4) != 0
			}
			var made []*protocol.CardView
			for i := range r.IntN(3) {
				c := keepBody(r)
				c.InstanceID, c.Controller = fmt.Sprintf("tap-keep-token-%d", i), st.me
				made = append(made, &c)
			}
			tapped := someOf(r, home)

			blockers := slices.DeleteFunc(slices.Clone(home), func(c *protocol.CardView) bool { return slices.Contains(tapped, c) })
			blockers = append(blockers, made...)
			// The same blockers in another order are the same defence.
			r.Shuffle(len(blockers), func(i, j int) { blockers[i], blockers[j] = blockers[j], blockers[i] })
			eq, killers := p.crackBackThreatSkip(st, blockers, skip)
			for range 2 {
				if gotEq, gotKillers := p.crackBackKept(st, blockers, skip); gotEq != eq || gotKillers != killers {
					t.Fatalf("board %d: remembered (%v, %d), a fresh read (%v, %d)", board, gotEq, gotKillers, eq, killers)
				}
				asked++
			}
			answers[tapKeepRead{eq, killers}] = true

			want := 0.0
			if len(tapped) > 0 {
				asked += 2
				eqIn, killIn := p.crackBackThreatSkip(st, home, skip)
				want = max(p.crackCost(st, eq, killers)-p.crackCost(st, eqIn, killIn), 0)
			}
			if got := p.tapKeepExtra(st, tapped, 0, skip, made); got != want {
				t.Fatalf("board %d: tapKeepExtra %v, by fresh reads %v", board, got, want)
			}
			if want > 0 {
				priced++
			}
		}
		read += len(st.crackMemo().tapKeeps.reads)
	}
	if read*2 > asked {
		t.Errorf("%d reads for %d asks: the memory is hardly used", read, asked)
	}
	if len(answers) < 200 || priced < 200 {
		t.Errorf("%d different answers and %d taps with a price: the boards prove little", len(answers), priced)
	}
}

// What a read depends on besides the blockers and the attackers left out
// asks again.
func TestTapKeepAsksAgainWhenTheStateMoves(t *testing.T) {
	board := func() (*Policy, *state, []*protocol.CardView) {
		p := New()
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
		"the state (a copy)": nil,
	} {
		p, st, home := board()
		p.crackBackKept(st, home, nil)
		k := st.crackMemory.tapKeeps
		// A mark on the kept answer shows who reads it.
		mark := tapKeepRead{eq: 86.23, killers: 7}
		for key := range k.reads {
			k.reads[key] = mark
		}
		if eq, _ := p.crackBackKept(st, home, nil); eq != mark.eq {
			t.Fatalf("%s: the answer is not kept on a state that has not moved", name)
		}
		if move == nil {
			cp := *st
			st = &cp
		} else {
			move(st)
		}
		wantEq, wantKillers := p.crackBackThreatSkip(st, home, nil)
		if eq, killers := p.crackBackKept(st, home, nil); eq != wantEq || killers != wantKillers {
			t.Errorf("%s moved: (%v, %d), a fresh read (%v, %d)", name, eq, killers, wantEq, wantKillers)
		}
	}
	p, st, home := board()
	p.crackBackKept(st, home, nil)
	other := New()
	other.cfg.CrackBackTrample = false
	other.crackBackKept(st, home, nil)
	if n := len(st.crackMemory.tapKeeps.reads); n != 2 {
		t.Errorf("two policies share a read: %d kept, want 2", n)
	}
}

// wideTapBoard is the bot at 40 life with n creatures of three kinds, all
// home, against one opponent's m, some of them tramplers.
func wideTapBoard(t *testing.T, n, m int) *state {
	t.Helper()
	me, opp := uuid.New(), uuid.NewString()
	var mine []protocol.CardView
	for i := range n {
		// Each token lies elsewhere on the table and has its own legal
		// targets, as a real board's do.
		x := float64(i)
		c := protocol.CardView{
			InstanceID: uuid.NewString(), Name: "Vampire", TypeLine: "Token Creature — Vampire", IsToken: true,
			Power: 1, Toughness: 1, Abilities: []string{"Lifelink"}, BattleX: &x, SummoningSick: i%5 == 0,
		}
		c.ActivatedAbilities = []protocol.ActivatedAbilityView{{TapCost: true, LegalTargets: &protocol.LegalTargetsView{Cards: []string{c.InstanceID}}}}
		switch i % 10 {
		case 3:
			c.Abilities = []string{"Flying", "Lifelink"}
		case 7:
			c.Name, c.Power, c.Toughness = "Vampire Knight", 2, 2
		}
		mine = append(mine, c)
	}
	v := planSeatView(me, mine)
	v.Seats = append(v.Seats, protocol.PlayerView{ID: opp, Life: 40})
	for i := range m {
		c := protocol.CardView{
			InstanceID: uuid.NewString(), Controller: opp, Owner: opp, Name: "Dinosaur",
			TypeLine: "Creature — Dinosaur", Power: 1 + i%3, Toughness: 2,
		}
		if i%8 == 0 {
			c.Power, c.Abilities = 4, []string{"Trample"}
		}
		v.Battlefield.Cards = append(v.Battlefield.Cards, c)
	}
	return New().newState(aiseat.Input{Seat: me, View: v})
}

// #9254's board, 250 creatures against 250: pricing a tap of every one of
// the bot's creatures reads the crack-back once with everything home and
// once without one of each kind. Before, it was 500 matchings of 250
// against 250.
func TestAWideBoardsTapsAreReadOnceAKind(t *testing.T) {
	p := New()
	st := wideTapBoard(t, 250, 250)
	home := homeBlockers(st)
	if len(home) != 250 {
		t.Fatalf("fixture: %d creatures home, want 250", len(home))
	}
	costs := map[string]float64{}
	for _, c := range home {
		v := p.offeredTapCost(st, c)
		kind := c.Name + fmt.Sprint(c.Abilities, c.SummoningSick)
		if was, ok := costs[kind]; ok && was != v {
			t.Fatalf("two of a kind (%s) cost %v and %v to tap", kind, was, v)
		}
		costs[kind] = v
	}
	k := st.crackMemory.tapKeeps
	if k == nil || len(k.kinds) != 3 || len(k.reads) != 1+3 {
		t.Fatalf("the taps of 250 creatures were read as %+v, want 3 kinds and 4 reads", k)
	}
}
