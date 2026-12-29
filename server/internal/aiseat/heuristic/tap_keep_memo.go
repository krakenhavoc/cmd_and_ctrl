package heuristic

import (
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// tap_keep_memo.go — #9254: the crack-back tapKeepExtra compares, read
// once for each set of blockers.
//
// Every move that taps a creature of the bot's is charged the crack-back
// with it tapped less the crack-back with it home, so the read with
// everything home was made again for every such move, and a board of a
// hundred equal tokens asked for a hundred reads with one of them gone. A
// read solves crackThrough's matching, which on 250 creatures against 250
// takes a good part of a second.
//
// The memory hangs off crackMemoState, so it belongs to one state and is
// dropped when the board, the bot's seat or its life moves
// (crackMemoInputs), and a state with noBlock set remembers nothing. What
// a read depends on besides is its key (tapKeepKey): the policy, the
// opponents, whose turn it is, the attackers left out, and the blockers.
//
// The blockers are keyed by how many of each kind there are, not by which:
// a read asks what a blocker could block and how much of a trampler it
// absorbs, never which one it is. The most profit a matching collects
// (maxWeightMatching) is the same whichever of two equal blockers it uses
// and in whatever order they come, and so is the set of attackers
// unblockedAt and menacePairs leave unblocked: each attacker in turn is
// stopped if it can be stopped together with those already stopped.

// tapKeepKey is what a crack-back read depends on that crackMemoInputs
// does not name.
type tapKeepKey struct {
	p      *Policy
	opps   **SeatEval // &st.opps[0]
	nopps  int
	myTurn bool
	// blockers is the count of each kind of blocker, and skip the
	// attackers left out.
	blockers, skip string
}

// tapKeepRead is one remembered crackBackThreatSkip answer.
type tapKeepRead struct {
	eq      float64
	killers int
}

// tapKeepMemo is the reads of one state, and the kinds of blocker they
// were asked with.
type tapKeepMemo struct {
	reads map[tapKeepKey]tapKeepRead
	// focusReads is crackBackRead with nothing skipped, for crackFocusCost
	// (crack_focus_memo.go, #9997).
	focusReads map[tapKeepKey]crackRead
	// spareKills is crackKills of one opponent's swing, for needsSpare
	// (spare_kills_memo.go, #9997).
	spareKills map[spareKillsKey]bool
	// kinds is one of each kind (blockerKind), and kindOf the kind of each
	// of the view's cards already looked at.
	kinds  []protocol.CardView
	kindOf map[*protocol.CardView]int
}

// crackBackKept is crackBackThreatSkip, from st's memory when it holds it.
func (p *Policy) crackBackKept(st *state, blockers []*protocol.CardView, skip map[string]bool) (eq float64, killers int) {
	m := st.crackMemo()
	if m == nil || len(st.opps) == 0 {
		return p.crackBackThreatSkip(st, blockers, skip)
	}
	k := m.tapKeepMemory()
	key := tapKeepKey{
		p: p, opps: &st.opps[0], nopps: len(st.opps), myTurn: st.myTurn,
		blockers: k.count(st, blockers), skip: skipKey(skip),
	}
	if r, ok := k.reads[key]; ok {
		return r.eq, r.killers
	}
	eq, killers = p.crackBackThreatSkip(st, blockers, skip)
	k.reads[key] = tapKeepRead{eq: eq, killers: killers}
	return eq, killers
}

// tapKeepMemory is m's tapKeepMemo, made when it has none.
func (m *crackMemoState) tapKeepMemory() *tapKeepMemo {
	if m.tapKeeps == nil {
		m.tapKeeps = &tapKeepMemo{reads: map[tapKeepKey]tapKeepRead{}, kindOf: map[*protocol.CardView]int{}}
	}
	return m.tapKeeps
}

// count names how many of each kind there are in blockers.
func (k *tapKeepMemo) count(st *state, blockers []*protocol.CardView) string {
	n := make([]int, len(k.kinds), len(k.kinds)+1)
	for _, c := range blockers {
		i := k.kind(st, c)
		for len(n) <= i {
			n = append(n, 0)
		}
		n[i]++
	}
	var b strings.Builder
	for i, x := range n {
		if x > 0 {
			b.WriteString(strconv.Itoa(i))
			b.WriteByte('x')
			b.WriteString(strconv.Itoa(x))
			b.WriteByte(' ')
		}
	}
	return b.String()
}

// kind is c's place in k.kinds, added when it is the first of its kind.
// Only the view's own cards are remembered by pointer: they are not
// written to once built. A token an activation would make is a new card
// each time it is asked about.
func (k *tapKeepMemo) kind(st *state, c *protocol.CardView) int {
	if i, ok := k.kindOf[c]; ok {
		return i
	}
	want := blockerKind(c)
	i := slices.IndexFunc(k.kinds, func(x protocol.CardView) bool {
		return x.Name == want.Name && x.Power == want.Power && x.Toughness == want.Toughness && reflect.DeepEqual(x, want)
	})
	if i < 0 {
		i = len(k.kinds)
		k.kinds = append(k.kinds, want)
	}
	if st.bf[c.InstanceID] == c {
		k.kindOf[c] = i
	}
	return i
}

// blockerKind is c without what tells two equal blockers apart: which
// object it is, where it lies on the table, whether it came in this turn,
// and its activated abilities, whose legal targets leave out the source.
// The crack-back reads none of these of a blocker (its InstanceID only
// under noBlock, when nothing is remembered). Everything else stays, so a
// field added to CardView tells kinds apart until it is named here.
func blockerKind(c *protocol.CardView) protocol.CardView {
	k := *c
	k.InstanceID = ""
	k.BattleX, k.BattleY = nil, nil
	k.SummoningSick = false
	k.ActivatedAbilities = nil
	return k
}

// skipKey names the attackers a read leaves out.
func skipKey(skip map[string]bool) string {
	var ids []string
	for id, out := range skip {
		if out {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	return strings.Join(ids, "\x00")
}
