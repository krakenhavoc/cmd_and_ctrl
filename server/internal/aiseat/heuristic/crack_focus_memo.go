package heuristic

import (
	"fmt"
	"reflect"
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// crack_focus_memo.go — #9997: the crack-back keepValue compares, read once
// for each set of blockers.
//
// keepValue charges an attack the crack-back with the attacker tapped less
// the crack-back with everyone home (crack_focus.go). The attack planner
// prices one move per attacker and target, so on a wide board the read with
// everyone home was made again for every move, and the read with one
// attacker gone once for every target it could swing at. Each read matches
// every opponent's swing against the home blockers (crackBackSwings,
// crackThrough) and asks whether their board answers a lone blocker
// (answeredKillers). In #9997's window, Bello's 34 permanents and an empty
// hand, the dry run of the attack after each equip move spent most of its
// time in these reads, most of them repeats.
//
// The memory hangs off crackMemoState, so it belongs to one state and is
// dropped when the board, the bot's seat or its life moves
// (crackMemoInputs), or when the attack offers are set again
// (noteAttackOffers); a state with noBlock set remembers nothing. What a
// read depends on besides is its key: the policy, the opponents and whose
// turn it is, as tap_keep_memo.go's, and the very blocker pointers it was
// asked with, in their order. A blocker a later ask copies and changes (a
// grown team, a pumped attacker) is another question.

// crackFocusMemoCheck makes every remembered answer price afresh too, and
// panics when the two differ. Tests turn it on.
var crackFocusMemoCheck = false

// crackFocusKey is what a crackFocusCost read depends on that
// crackMemoInputs does not name, but its blockers.
type crackFocusKey struct {
	p      *Policy
	opps   **SeatEval // &st.opps[0]
	nopps  int
	myTurn bool
	ids    string
	// skip is the sure killers left out of the expected damage
	// (crack_sure_killer.go, #9937).
	skip string
}

// crackFocusEntry is one remembered read, with the blockers it was asked
// with.
type crackFocusEntry struct {
	home []*protocol.CardView
	cost float64
}

// crackFocusCostOf is crackFocusCost, from st's memory when it holds it.
func (p *Policy) crackFocusCostOf(st *state, home []*protocol.CardView, skip map[string]bool) float64 {
	m := st.crackMemo()
	if m == nil || len(st.opps) == 0 {
		return p.crackFocusCost(st, home, skip)
	}
	key := crackFocusKey{p: p, opps: &st.opps[0], nopps: len(st.opps), myTurn: st.myTurn, ids: crackMemoKey("", nil, home), skip: skipKey(skip)}
	for _, e := range m.focus[key] {
		if slices.Equal(e.home, home) {
			if crackFocusMemoCheck {
				if fresh := p.crackFocusCost(st, home, skip); fresh != e.cost {
					panic(fmt.Sprintf("crackFocusCostOf: remembered %v, fresh %v", e.cost, fresh))
				}
			}
			return e.cost
		}
	}
	cost := p.crackFocusCost(st, home, skip)
	if m.focus == nil {
		m.focus = map[crackFocusKey][]crackFocusEntry{}
	}
	m.focus[key] = append(m.focus[key], crackFocusEntry{home: slices.Clone(home), cost: cost})
	return cost
}

// crackBackReadKept is crackBackRead, from st's memory
// when it holds it. As tap_keep_memo.go's reads, it is keyed by how many of
// each kind of blocker there are: a read never asks which blocker is which,
// so the read with one Squirrel token gone is the same whichever goes. Its
// swings are not written to once it is made.
func (p *Policy) crackBackReadKept(st *state, home []*protocol.CardView, skip map[string]bool) crackRead {
	m := st.crackMemo()
	if m == nil || len(st.opps) == 0 {
		return p.crackBackRead(st, home, skip)
	}
	k := m.tapKeepMemory()
	key := tapKeepKey{p: p, opps: &st.opps[0], nopps: len(st.opps), myTurn: st.myTurn, blockers: k.count(st, home), skip: skipKey(skip)}
	if r, ok := k.focusReads[key]; ok {
		if crackFocusMemoCheck {
			if fresh := p.crackBackRead(st, home, skip); !reflect.DeepEqual(fresh, r) {
				panic(fmt.Sprintf("crackBackReadKept: remembered %+v, fresh %+v", r, fresh))
			}
		}
		return r
	}
	r := p.crackBackRead(st, home, skip)
	if k.focusReads == nil {
		k.focusReads = map[tapKeepKey]crackRead{}
	}
	k.focusReads[key] = r
	return r
}
