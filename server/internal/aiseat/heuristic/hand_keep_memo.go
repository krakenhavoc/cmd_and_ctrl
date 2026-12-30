package heuristic

import (
	"bytes"
	"reflect"
	"sync"
	"unsafe"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// hand_keep_memo.go — #9948, #9943: each card in hand is priced to keep
// once per state, not once for every move that asks.
//
// handKeepValue is the price of keeping one card in hand. Loot and
// discard casts (resolutionDiscardPayoff), the plan's loot fodder
// (noteLootFodder), the end-step draw rungs and discard choices
// (valueKeptInHand) each price the whole hand again for every move or
// option they compare, and a land's price reads every other card in hand
// twice (landKeepValue), so a 20-card hand cost hundreds of thousands of
// manaShort reads in one main phase: 0.5–0.65 s for seed 5006's Esper seat
// on curated table 1, turn 12, and 69% of the twelve slowest decisions
// bot295 profiled. A card's keep price depends on the state and the card,
// never on the move asked about.
//
// The state is changed in place while a decision is priced: a seat is
// swapped for one with a card out of hand (withHandOut, cleanup_kept_hand.go),
// a flag is set for one question and cleared after, a map is filled.
// Rather than name the fields a keep price reads, the memory is keyed by
// all of them: a shallow copy of the state as it stood (handKeepSnap),
// with only the fields that are themselves pure memories left out
// (handKeepMemoSkip), plus the size of every map in it, the policy's
// Config and the bot's life. A state that differs in any byte of that is
// priced afresh, so a field added to the state is part of the key until
// someone names it as a memory. A difference that changes no price
// (padding, a string rebuilt with the same text) costs a fresh read, never
// a wrong one.
//
// Only cards that are the seat's own hand rows are remembered, by their
// place in it: a card built for one question (a library card, a copy with
// its X filled in) may share an instance ID with a hand card and differ
// from it, so it is always priced afresh.

// handKeepMemoSkip is the state's fields that only remember answers
// worked out from the rest: setting one changes no keep price.
var handKeepMemoSkip = map[string]bool{
	"triggerTraits":  true,
	"counterHosts":   true,
	"leaderMemo":     true,
	"hasteRuns":      true,
	"hasteRunsOwner": true,
	"hasteRunsView":  true,
	"crackMemory":    true,
	"pairs":          true,
	"blockReads":     true,
	"handKeeps":      true,
	"cleanupPrices":  true,
	// bf_order.go (#10238): bfCards' order of the bf map.
	"bfOrder": true,
}

// handKeepLayout is where in a state the skipped fields and the maps lie.
type handKeepLayout struct {
	skip  []handKeepField // zeroed in a snapshot
	maps  []handKeepField // sized in a snapshot
	spans [][2]uintptr    // the bytes compared: all but the skipped fields'
}

type handKeepField struct {
	off uintptr
	typ reflect.Type
}

var handKeepFields = sync.OnceValue(func() handKeepLayout {
	var l handKeepLayout
	t := reflect.TypeFor[state]()
	from := uintptr(0)
	for i := range t.NumField() {
		f := t.Field(i)
		hf := handKeepField{off: f.Offset, typ: f.Type}
		switch {
		case handKeepMemoSkip[f.Name]:
			l.skip = append(l.skip, hf)
			if f.Offset > from {
				l.spans = append(l.spans, [2]uintptr{from, f.Offset})
			}
			from = f.Offset + f.Type.Size()
		case f.Type.Kind() == reflect.Map:
			l.maps = append(l.maps, hf)
		}
	}
	if t.Size() > from {
		l.spans = append(l.spans, [2]uintptr{from, t.Size()})
	}
	return l
})

// handKeepSnap is what a keep price is read from: the state's own bytes
// (its memories zeroed, so a snapshot holds no older memory alive), the
// size of each of its maps, the Config and the bot's life.
type handKeepSnap struct {
	st   state
	lens []int
	cfg  Config
	life int
	// hand is the seat's hand rows: the seat is a pointer the state's
	// bytes name, its hand a slice behind it.
	hand  *protocol.CardView
	nhand int
	// rows is a copy of the bytes of what the state points at that a
	// pricer could edit in place (handKeepRows).
	rows [][]byte
}

// handKeepRows is the bytes, as they stand, of what st points at that a
// price reads and a pricer could edit in place rather than copy: the
// battlefield's and the stack's cards, every seat, the bot's seat with its
// hand and graveyard, and each seat's evaluation. A field written into
// any of them (a card's toughness, a seat's life) changes these bytes. A
// slice or map inside a card written in place does not; 26 arena games
// with handKeepMemoCheck on found no price that moved under one state.
func handKeepRows(st *state, each func([]byte)) {
	if v := st.view; v != nil {
		each(sliceBytes(v.Battlefield.Cards))
		each(sliceBytes(v.Stack.Cards))
		each(sliceBytes(v.Seats))
	}
	if st.seat != nil {
		each(rawBytes(st.seat))
		each(sliceBytes(st.seat.Hand.Cards))
		each(sliceBytes(st.seat.Graveyard.Cards))
	}
	if st.myEval != nil {
		each(rawBytes(st.myEval))
	}
	for _, o := range st.opps {
		if o != nil {
			each(rawBytes(o))
		}
	}
}

func sliceBytes[T any](s []T) []byte {
	if len(s) == 0 {
		return nil
	}
	return unsafe.Slice((*byte)(unsafe.Pointer(&s[0])), uintptr(len(s))*unsafe.Sizeof(s[0]))
}

// snapOf is st and cfg as they stand.
func snapOf(st *state, cfg *Config) *handKeepSnap {
	l := handKeepFields()
	s := &handKeepSnap{st: *st, cfg: *cfg, lens: make([]int, len(l.maps)), life: lifeOf(st)}
	s.hand, s.nhand = handRows(st)
	handKeepRows(st, func(b []byte) { s.rows = append(s.rows, bytes.Clone(b)) })
	base := unsafe.Pointer(&s.st)
	for _, f := range l.skip {
		reflect.NewAt(f.typ, unsafe.Add(base, f.off)).Elem().SetZero()
	}
	for i, f := range l.maps {
		s.lens[i] = reflect.NewAt(f.typ, unsafe.Add(base, f.off)).Elem().Len()
	}
	return s
}

func handRows(st *state) (*protocol.CardView, int) {
	hand := st.seatHand()
	if len(hand) == 0 {
		return nil, 0
	}
	return &hand[0], len(hand)
}

func lifeOf(st *state) int {
	if st.myEval == nil {
		return 0
	}
	return st.myEval.Life
}

func rawBytes[T any](p *T) []byte {
	return unsafe.Slice((*byte)(unsafe.Pointer(p)), unsafe.Sizeof(*p))
}

// holds reports whether s was taken from st and cfg as they stand now.
func (s *handKeepSnap) holds(st *state, cfg *Config) bool {
	if h, n := handRows(st); s.life != lifeOf(st) || s.hand != h || s.nhand != n || !bytes.Equal(rawBytes(&s.cfg), rawBytes(cfg)) {
		return false
	}
	l := handKeepFields()
	was, now := rawBytes(&s.st), rawBytes(st)
	for _, sp := range l.spans {
		if !bytes.Equal(was[sp[0]:sp[1]], now[sp[0]:sp[1]]) {
			return false
		}
	}
	base := unsafe.Pointer(st)
	for i, f := range l.maps {
		if s.lens[i] != reflect.NewAt(f.typ, unsafe.Add(base, f.off)).Elem().Len() {
			return false
		}
	}
	same, i := true, 0
	handKeepRows(st, func(b []byte) {
		same = same && i < len(s.rows) && bytes.Equal(s.rows[i], b)
		i++
	})
	return same && i == len(s.rows)
}

// handKeepMemo is one state's keep prices, by place in hand.
type handKeepMemo struct {
	in   *handKeepSnap
	vals []float64
	have []bool
}

// handKeepMemoKept is how many states' prices a state remembers. A
// pricer that sets a flag for one question and clears it after
// (endStepDrawValue's drawAtEndStep) moves the state between two inputs
// and back many times in one decision; one memory per input lets each
// side keep its prices.
const handKeepMemoKept = 4

// handKeepMemos is the memories, the one asked most recently first.
type handKeepMemos struct {
	recent []*handKeepMemo
}

// handKeepMemoFor is the memory taken from st and cfg as they stand, made
// afresh when none is.
func (st *state) handKeepMemoFor(cfg *Config) *handKeepMemo {
	if st.handKeeps == nil {
		st.handKeeps = &handKeepMemos{}
	}
	r := st.handKeeps.recent
	for i, m := range r {
		if m.in.holds(st, cfg) {
			copy(r[1:i+1], r[:i])
			r[0] = m
			return m
		}
	}
	n := len(st.seatHand())
	m := &handKeepMemo{in: snapOf(st, cfg), vals: make([]float64, n), have: make([]bool, n)}
	if len(r) < handKeepMemoKept {
		r = append(r, nil)
	}
	copy(r[1:], r)
	r[0] = m
	st.handKeeps.recent = r
	return m
}

// handKeepMemoCheck makes every remembered price be worked out again and
// compared (tests only).
var handKeepMemoCheck bool

// handKeepMemoOff turns the memory off (tests and measurement only).
var handKeepMemoOff bool

// handIndex is c's place in the bot's hand, or -1 when c is not one of
// its rows.
func (st *state) handIndex(c *protocol.CardView) int {
	hand := st.seatHand()
	if len(hand) == 0 || c == nil {
		return -1
	}
	p, first := uintptr(unsafe.Pointer(c)), uintptr(unsafe.Pointer(&hand[0]))
	size := unsafe.Sizeof(hand[0])
	if p < first || p >= first+uintptr(len(hand))*size || (p-first)%size != 0 {
		return -1
	}
	return int((p - first) / size)
}

// handKeepValue is handKeepValueNow, from st's memory when it holds it.
func (st *state) handKeepValue(cfg Config, c *protocol.CardView) float64 {
	i := st.handIndex(c)
	if i < 0 || handKeepMemoOff {
		return st.handKeepValueNow(cfg, c)
	}
	m := st.handKeepMemoFor(&cfg)
	if m.have[i] {
		if handKeepMemoCheck {
			if fresh := st.handKeepValueNow(cfg, c); fresh != m.vals[i] {
				panic("hand keep memo: " + c.InstanceID + " moved under one state")
			}
		}
		return m.vals[i]
	}
	v := st.handKeepValueNow(cfg, c)
	// The price may have set something in place on its way (a memory of
	// its own, a map it fills): keep it only if the inputs stand.
	if m.in.holds(st, &cfg) {
		m.vals[i], m.have[i] = v, true
	}
	return v
}
