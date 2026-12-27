package game

import (
	"encoding/binary"

	"github.com/google/uuid"
)

// autotap_held_solve_memo.go — #8623: the held-card judge's solves, kept
// for the pass.
//
// heldJudge asks "could this cost be paid from the sources not in this
// set?" for every held card, of every plan it weighs. The climbs, swaps
// and retries of one payment weigh many of the same plans, and the
// enumerator asks every castable card's payment about the same held cards
// once per keep-lock group, so on a wide mana board most of those
// questions had been answered a moment before. Wide table 1, seed 1064,
// spent a third of its CPU there.
//
// A solve's wish is neutral (heldJudge.solveWish), so its answer is a
// function of the board, the controller, the cost, the sources left out,
// the permanents the plan only taps, whether life may be spent, and which
// of the three planners is asked. The board is fixed for a memo's life
// (ManaSourceMemo), and heldSolveKey spells out the rest exactly, so an
// answer read back is the answer the solve would give. The judge still
// counts every question against its cap, answered from here or not, so a
// plan is scored as it was.

// heldSolveKind is which planner a kept answer came from.
type heldSolveKind byte

const (
	heldSolvePlain heldSolveKind = iota
	heldSolveCheapCosted
	heldSolveCosted
	heldSolveDearLeft
)

// heldSolve is one kept answer. pairs is what the solve's gather noted on
// its wish (notePairs).
type heldSolve struct {
	ok, pairs bool
}

// heldSolveMemo is the kept answers of one controller in one pass.
type heldSolveMemo struct {
	// index numbers each permanent or card a key has named.
	index   map[uuid.UUID]int
	answers map[string]heldSolve
	buf     []byte
	bits    []byte
	// Asked and Solved count the questions and the solves made, for the
	// tests.
	Asked, Solved int
}

// heldSolves is the pass's kept answers for `controller`. A cast memo
// keeps them on its pass, as it does the neutral gathers they are made
// from. Nil when the wish prices the hand from anywhere but the pass's
// own memo, since the needs are part of the gather.
func (m *ManaSourceMemo) heldSolves(controller uuid.UUID, needs *handNeedMemo) *heldSolveMemo {
	if m == nil {
		return nil
	}
	if m.parent != nil {
		return m.parent.heldSolves(controller, needs)
	}
	if m.noHeldSolves || (needs != nil && needs != m.needs[controller]) {
		return nil
	}
	h := m.solves[controller]
	if h == nil {
		h = &heldSolveMemo{index: map[uuid.UUID]int{}, answers: map[string]heldSolve{}}
		if m.solves == nil {
			m.solves = map[uuid.UUID]*heldSolveMemo{}
		}
		m.solves[controller] = h
	}
	return h
}

// remember answers a question from the pass's memo, asking `solve` the
// first time. `solve` returns whether a plan exists and whether its
// gather met a tap-then-sacrifice pair.
func (j *heldJudge) remember(kind heldSolveKind, cost ParsedCost, out map[uuid.UUID]bool, solve func() heldSolve) heldSolve {
	var needs *handNeedMemo
	if j.wish != nil {
		needs = j.wish.needs
	}
	h := j.sources.heldSolves(j.controller, needs)
	if h == nil {
		return solve()
	}
	h.Asked++
	if !h.key(kind, j.painless, cost, out, j.tapped) {
		h.Solved++
		return solve()
	}
	if got, ok := h.answers[string(h.buf)]; ok {
		return got
	}
	key := string(h.buf)
	h.Solved++
	got := solve()
	h.answers[key] = got
	return got
}

// key writes the question into h.buf. False for a cost with a part no
// held card's solve reads (a fold, {X}, a land drop), which is not kept.
func (h *heldSolveMemo) key(kind heldSolveKind, painless bool, cost ParsedCost, out, tapped map[uuid.UUID]bool) bool {
	// TestHeldSolveKeyReadsEveryCostField holds this to the whole struct.
	if cost.folded.n != 0 || cost.LandDrops != 0 || cost.XSlots != 0 || cost.VarSlots != 0 || cost.XReduced != 0 ||
		cost.SpendOnly != nil || cost.SourceOnly != 0 {
		return false
	}
	b := append(h.buf[:0], byte(kind), boolByte(painless), boolByte(cost.HasPhyrexian), boolByte(cost.HasSnow))
	b = binary.AppendVarint(b, int64(cost.Generic))
	b = binary.AppendUvarint(b, uint64(len(cost.Required)))
	for i := range cost.Required {
		b = appendRequirementKey(b, &cost.Required[i])
	}
	// Three bits a card: left out, left out only as a sacrifice, tapped.
	h.bits = h.bits[:0]
	for id, full := range out {
		if full {
			h.mark(id, 0)
		} else {
			h.mark(id, 1)
		}
	}
	for id, on := range tapped {
		if on {
			h.mark(id, 2)
		}
	}
	for len(h.bits) > 0 && h.bits[len(h.bits)-1] == 0 {
		h.bits = h.bits[:len(h.bits)-1]
	}
	h.buf = append(b, h.bits...)
	return true
}

// mark sets bit `which` of card `id`.
func (h *heldSolveMemo) mark(id uuid.UUID, which int) {
	i, ok := h.index[id]
	if !ok {
		i = len(h.index)
		h.index[id] = i
	}
	bit := i*3 + which
	for len(h.bits) <= bit/8 {
		h.bits = append(h.bits, 0)
	}
	h.bits[bit/8] |= 1 << (bit % 8)
}

// appendRequirementKey writes every field of r
// (TestHeldSolveKeyReadsEveryCostField).
func appendRequirementKey(b []byte, r *ColorRequirement) []byte {
	b = binary.AppendUvarint(b, uint64(len(r.Options)))
	for _, o := range r.Options {
		b = binary.AppendUvarint(b, uint64(len(o)))
		b = append(b, o...)
	}
	b = binary.AppendVarint(b, int64(r.NumericAlt))
	for _, on := range [...]bool{r.Phyrexian, r.HasNumericAlt, r.Snow, r.Legendary, r.Rainbow, r.AnyMana, r.LifeGranted, r.SnowAny} {
		b = append(b, boolByte(on))
	}
	return b
}

func boolByte(on bool) byte {
	if on {
		return 1
	}
	return 0
}
