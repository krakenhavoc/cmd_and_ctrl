package heuristic

import (
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// race_memo.go — #7962: one board's race estimates, made once.
//
// The attack planner asks raceNumbers about the same swing at the same
// defender several times over one board: the race tries every prefix of
// the attack order (raceWith), the attrition search tries the same
// prefixes (attritionLine), its second pass tries them all again with the
// commander cast again, and the boards an exchange leads to are the same
// in both passes. On the crowded boards of #7962's repro each dry run of
// the planner made most of its estimates more than once.
//
// The memory hangs off crackMemoState, so it belongs to one state and is
// dropped when any input that names moves (crackMemoInputs); a state with
// noBlock set remembers nothing. An entry is kept with the very card
// pointers it was asked with. Nothing in a raceEval, nor in a board
// afterExchange made, is written to once it is built, so an answer can be
// handed out again.

// raceMemoEntry is one remembered raceNumbers answer.
type raceMemoEntry struct {
	p               *Policy
	def             SeatEval
	swing, blockers []*protocol.CardView
	// e is raceFirst's until done, and then raceRest's as well.
	e    raceEval
	done bool
}

// exchangeMemoEntry is one remembered afterExchange board.
type exchangeMemoEntry struct {
	def    SeatEval
	o      outcome
	sure   int
	crack  int
	next   *state
	nextID *SeatEval
}

// raceNumbers is the three-number estimate for one swing at def
// (raceNumbersNow), from st's memory when it holds it.
func (p *Policy) raceNumbers(st *state, def *SeatEval, swing, blockers []*protocol.CardView) raceEval {
	r := p.raceEntry(st, def, swing, blockers)
	if r == nil {
		return p.raceNumbersNow(st, def, swing, blockers)
	}
	return r.whole(st)
}

// raceIfAny is raceNumbers when the swing races (raceFails), and not ok when
// it does not. A swing that fails against the defender's first answer is not
// asked against the others.
func (p *Policy) raceIfAny(st *state, def *SeatEval, swing, blockers []*protocol.CardView) (e raceEval, ok bool) {
	r := p.raceEntry(st, def, swing, blockers)
	if r == nil {
		e = p.raceNumbersNow(st, def, swing, blockers)
	} else {
		if r.e.raceFails(st, def) {
			return raceEval{}, false
		}
		e = r.whole(st)
	}
	return e, !e.raceFails(st, def)
}

// raceEntry is the remembered estimate of one swing, made as far as
// raceFirst when it is new; nil when st must not remember.
func (p *Policy) raceEntry(st *state, def *SeatEval, swing, blockers []*protocol.CardView) *raceMemoEntry {
	m := st.crackMemo()
	if m == nil {
		return nil
	}
	key := crackMemoKey(def.ID, swing, nil)
	for _, r := range m.races[key] {
		if r.p == p && r.def == *def && slices.Equal(r.swing, swing) && slices.Equal(r.blockers, blockers) {
			return r
		}
	}
	st.makePairTable()
	m.tick(swing, blockers)
	r := &raceMemoEntry{p: p, def: *def, swing: slices.Clone(swing), blockers: slices.Clone(blockers)}
	r.e = p.raceFirst(st, def, r.swing, r.blockers)
	if m.races == nil {
		m.races = map[string][]*raceMemoEntry{}
	}
	m.races[key] = append(m.races[key], r)
	return r
}

// whole is the entry's estimate against every answer of the defender's.
func (r *raceMemoEntry) whole(st *state) raceEval {
	if !r.done {
		r.p.raceRest(st, &r.def, r.swing, r.blockers, &r.e)
		r.done = true
	}
	return r.e
}

// afterExchange is the board an exchange leaves (afterExchangeNow), from
// st's memory when it holds it, so that board's own memory is met again
// too.
func (st *state) afterExchange(def *SeatEval, o outcome, x exchange) (*state, *SeatEval) {
	m := st.crackMemo()
	if m == nil {
		return st.afterExchangeNow(def, o, x)
	}
	var b strings.Builder
	b.WriteString(def.ID)
	for _, n := range []int{x.sure, x.crack, len(o.mineDead), len(o.mineBack), len(o.mineReady), len(o.theirDead)} {
		b.WriteByte(',')
		b.WriteString(strconv.Itoa(n))
	}
	key := b.String()
	for _, r := range m.nexts[key] {
		if r.def == *def && r.sure == x.sure && r.crack == x.crack &&
			maps.Equal(r.o.mineDead, o.mineDead) && maps.Equal(r.o.mineBack, o.mineBack) &&
			maps.Equal(r.o.mineReady, o.mineReady) && maps.Equal(r.o.theirDead, o.theirDead) {
			return r.next, r.nextID
		}
	}
	next, nd := st.afterExchangeNow(def, o, x)
	if m.nexts == nil {
		m.nexts = map[string][]exchangeMemoEntry{}
	}
	m.nexts[key] = append(m.nexts[key], exchangeMemoEntry{def: *def, o: o, sure: x.sure, crack: x.crack, next: next, nextID: nd})
	return next, nd
}

// withoutSpareTrades is st with the race's defender making no trade for an
// ordinary attacker (noSpareTrades): one copy a state, so that the
// estimates made on it are remembered as well.
func (st *state) withoutSpareTrades() *state {
	m := st.crackMemo()
	if m != nil && m.spareless != nil {
		return m.spareless
	}
	other := *st
	other.noSpareTrades = true
	if m != nil {
		m.spareless = &other
	}
	return &other
}
