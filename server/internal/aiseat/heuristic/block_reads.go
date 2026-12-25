package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_reads.go — #7962: one block window's board, read once.
//
// decideBlock prices every block on offer, and several of its prices scan
// every block on offer again: a chump's damage stopped elsewhere
// (neededElsewhere), the partner of a double block (pairBlockValue), a gang
// (freeGangKill). Each scan decoded every move's JSON, looked for each
// attacker's blockers over the whole battlefield, and priced the same
// creatures' loss again. A token board offers a thousand blocks and more
// (44 attackers and 24 blockers is 1,056), so the window cost the square of
// that: 5 to 8 seconds a decision on turn 9 of an ordinary token game.
//
// blockReads keeps what those scans read. It is attached by decideBlock to
// the state it prices the moves on, once nothing decideBlock sets on that
// state is still to change, and taken off when it returns. A struct copy of
// the state, or one whose view was swapped, does not read it.
type blockReads struct {
	owner *state
	view  *protocol.GameView
	moves []legal.Move

	offers []blockOffer
	// single is, per attacker, the declare_blocker moves on offer for it,
	// by index into moves, in move order.
	single map[string][]int
	// on is blockersOn per attacker.
	on map[string][]*protocol.CardView
	// loss and credit are blockerLoss and ownDeathCredit per creature.
	loss, credit map[*protocol.CardView]float64
	// safe is neededElsewhere's blocks; nil until it is asked.
	safe *safeBlocks
}

// blockOffer is one move as blockMove reads it. atk is nil for a move that
// is no block, or one whose cards are not on the board.
type blockOffer struct {
	atk    *protocol.CardView
	adding []*protocol.CardView
}

// readBlocks attaches a blockReads of moves to st.
func (st *state) readBlocks(moves []legal.Move) {
	r := &blockReads{
		owner: st, view: st.view, moves: moves,
		offers: make([]blockOffer, len(moves)),
		single: map[string][]int{},
		on:     map[string][]*protocol.CardView{},
		loss:   map[*protocol.CardView]float64{},
		credit: map[*protocol.CardView]float64{},
	}
	for i := range moves {
		if moves[i].Kind != legal.KindBlock {
			continue
		}
		atk, adding := st.blockMove(moves[i])
		if atk == nil {
			continue
		}
		// Clipped: a caller's append copies.
		r.offers[i] = blockOffer{atk: atk, adding: slices.Clip(adding)}
		if moves[i].Type != legal.TypeDeclareBlockers {
			r.single[atk.InstanceID] = append(r.single[atk.InstanceID], i)
		}
	}
	st.blockReads = r
}

// reads is st's blockReads when st may read it.
func (st *state) reads() *blockReads {
	if r := st.blockReads; r != nil && r.owner == st && r.view == st.view {
		return r
	}
	return nil
}

// readsOf is reads when it was made of these moves.
func (st *state) readsOf(moves []legal.Move) *blockReads {
	r := st.reads()
	if r == nil || len(moves) == 0 || len(r.moves) != len(moves) || &r.moves[0] != &moves[0] {
		return nil
	}
	return r
}

// blockOffer is blockMove(moves[i]), decoded once a window.
func (st *state) blockOffer(moves []legal.Move, i int) (*protocol.CardView, []*protocol.CardView) {
	if r := st.readsOf(moves); r != nil && moves[i].Kind == legal.KindBlock {
		return r.offers[i].atk, r.offers[i].adding
	}
	return st.blockMove(moves[i])
}

// singleBlocks is the indexes of the declare_blocker moves that block atkID,
// in move order.
func (st *state) singleBlocks(moves []legal.Move, atkID string) []int {
	if r := st.readsOf(moves); r != nil {
		return r.single[atkID]
	}
	var out []int
	for i := range moves {
		if moves[i].Kind != legal.KindBlock || moves[i].Type == legal.TypeDeclareBlockers {
			continue
		}
		if a, _ := st.blockMove(moves[i]); a != nil && a.InstanceID == atkID {
			out = append(out, i)
		}
	}
	return out
}

// safeBlocks is the single blocks on offer in which the blocker lives and
// stops some damage, over the attackers nothing blocks yet.
type safeBlocks struct {
	atks, free []*protocol.CardView
	pair       map[safePair]bool
	// with is, per attacker left out, the power the others' matching over
	// all of free leaves through; short is shortfall's answers.
	with  map[string]int
	short map[string]int
}

type safePair struct{ a, b string }

// safeBlocksOf reads the safe blocks off moves.
func (p *Policy) safeBlocksOf(st *state, moves []legal.Move) *safeBlocks {
	r := st.readsOf(moves)
	if r != nil && r.safe != nil {
		return r.safe
	}
	s := &safeBlocks{pair: map[safePair]bool{}, with: map[string]int{}, short: map[string]int{}}
	seenA, seenB := map[string]bool{}, map[string]bool{}
	for i := range moves {
		if moves[i].Kind != legal.KindBlock || moves[i].Type == legal.TypeDeclareBlockers {
			continue
		}
		a, bs := st.blockOffer(moves, i)
		if a == nil || len(bs) != 1 || len(blockersOn(st, a.InstanceID)) > 0 {
			continue
		}
		b := bs[0]
		if b.BlockingTarget != "" || len(b.BlockingTargets) > 0 {
			continue
		}
		if containsCard(p.blockLosses(st, a, bs), b) || p.blockConnects(a, bs) >= p.blockConnects(a, nil) {
			continue
		}
		s.pair[safePair{a.InstanceID, b.InstanceID}] = true
		if !seenA[a.InstanceID] {
			seenA[a.InstanceID] = true
			s.atks = append(s.atks, a)
		}
		if !seenB[b.InstanceID] {
			seenB[b.InstanceID] = true
			s.free = append(s.free, b)
		}
	}
	if r != nil {
		r.safe = s
	}
	return s
}

// shortfall is how much more of the attackers' power, other than atkID's,
// gets through the safe blocks with adding's creatures spent than with them
// free. The matchings are optimal (matchBlocks), so which order the
// creatures come in, and a creature with no safe block left, change neither
// number.
func (s *safeBlocks) shortfall(atkID string, adding []*protocol.CardView) int {
	key := atkID
	spends := false
	for _, b := range adding {
		key += "|" + b.InstanceID
		spends = spends || containsCard(s.free, b)
	}
	if !spends {
		return 0
	}
	if n, ok := s.short[key]; ok {
		return n
	}
	atks := withoutID(s.atks, atkID)
	can := func(a, b *protocol.CardView) bool { return s.pair[safePair{a.InstanceID, b.InstanceID}] }
	with, ok := s.with[atkID]
	if !ok {
		with, _ = matchBlocks(false, atks, s.free, can)
		s.with[atkID] = with
	}
	without := make([]*protocol.CardView, 0, len(s.free))
	for _, b := range s.free {
		if !containsCard(adding, b) {
			without = append(without, b)
		}
	}
	wo, _ := matchBlocks(false, atks, without, can)
	n := max(wo-with, 0)
	s.short[key] = n
	return n
}
