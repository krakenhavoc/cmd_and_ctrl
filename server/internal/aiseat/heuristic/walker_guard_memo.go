package heuristic

import (
	"fmt"
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// walker_guard_memo.go — #9997: the planeswalker guard keepValue compares,
// read once for each set of blockers.
//
// homeJobs (attack_home_jobs.go, #8135) charges an attack what its
// attacker's absence does to the bot's planeswalkers: the chance each
// lives through every opponent's turn with everyone home, less that
// chance with the attacker gone. The attack planner prices one move per
// attacker and target, so the read with everyone home was made again for
// every move and the read with one attacker gone once for every target.
// Each read matches every opponent's swing against the home blockers
// (crackUnblocked) once per planeswalker. On wide table 2's Atraxa
// superfriends seat (seed 2920502, turn 12, 115 moves) these repeats were
// a fifth of the decision, inside the attack dry run of every equip move.
//
// The memory hangs off crackMemoState, as crack_focus_memo.go's does: it
// belongs to one state, is dropped when the board, the bot's seat or its
// life moves (crackMemoInputs) or when the attack offers are set again
// (noteAttackOffers), and a state with noBlock set remembers nothing. As
// tap_keep_memo.go's reads, it is keyed by the policy, the opponents, whose
// turn it is and how many of each kind of blocker there are: crackUnblocked
// leaves the same attackers unblocked whichever of two equal blockers is
// home (#9254), so the home with one Angel token gone is the same
// whichever goes.

// walkerGuardMemoCheck makes every remembered answer read afresh too, and
// panics when the two differ. Tests turn it on.
var walkerGuardMemoCheck = false

// walkerAliveKept is walkerAlive, from st's memory when it holds it. The
// slice it returns is not written to.
func (p *Policy) walkerAliveKept(st *state, home []*protocol.CardView) []float64 {
	m := st.crackMemo()
	if m == nil || len(st.opps) == 0 {
		return p.walkerAlive(st, home)
	}
	k := m.tapKeepMemory()
	key := tapKeepKey{p: p, opps: &st.opps[0], nopps: len(st.opps), myTurn: st.myTurn, blockers: k.count(st, home)}
	if alive, ok := m.walkerGuards[key]; ok {
		if walkerGuardMemoCheck {
			if fresh := p.walkerAlive(st, home); !slices.Equal(fresh, alive) {
				panic(fmt.Sprintf("walkerAliveKept: remembered %v, fresh %v", alive, fresh))
			}
		}
		return alive
	}
	alive := p.walkerAlive(st, home)
	if m.walkerGuards == nil {
		m.walkerGuards = map[tapKeepKey][]float64{}
	}
	m.walkerGuards[key] = alive
	return alive
}
