package heuristic

import (
	"maps"
	"slices"
	"strconv"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// haste_share.go — #7962: one decision's haste-move dry runs, run once.
//
// DecideTraced ranks every move (Rank) and then decides (decide), and
// each builds its own state from the same input. On a board with haste
// Equipment, hasteMoveByPlan prices each move of it by a whole dry run
// of the attack planner (plannedAttack), plus one on the board as it
// stands (hasteBase), so every dry run ran twice. In #7962's repro that
// was half of all the time spent deciding.
//
// A hasteShare carries the dry runs' answers from Rank's state to
// decide's, for one DecideTraced call. An answer depends only on the
// Config, the aggression memory the dry run copies, the board, the bot's
// seat and opponents, the spare mana and the move (the creature the
// Equipment goes to, the one it leaves, and whether that one entered
// this turn). So a state takes an answer only when:
//
//   - it is the state Rank or decide built from the call's input, not a
//     copy of one (shareOwner) nor a state whose view was swapped;
//   - its battlefield is the very slice the first state read (views are
//     read-only once built, and newState's copies come from one memo);
//   - the bot's seat, its opponents in order and the aggression memory
//     are as they were when the answer was kept, and the spare mana is
//     part of the key.
//
// Anything else asks afresh, as before.
type hasteShare struct {
	seat  uuid.UUID
	cards *protocol.CardView // &Battlefield.Cards[0] of the first state, nil until one attaches
	n     int
	me    string
	opps  []string
	agg   aggression
	base  map[int]map[string]string // spare mana → hasteBase's answer
	// baseRuns is the base run's meter by spare mana (meteredBase,
	// equip_dry_run_cap.go, #10267).
	baseRuns map[int]baseRun
	moved    map[string]map[string]string
	// splits is judgeEquipSplit's answers (equip_split.go, #8623): two
	// dry runs each, by the Equipment, its host, its target and the spare
	// mana. They read what the dry runs read.
	splits map[string]equipSplit
}

// shareHasteRuns attaches the call's hasteShare to st, a state Rank or
// decide built from the call's input. A nil share leaves st alone.
func (p *Policy) shareHasteRuns(st *state, seat uuid.UUID) {
	h := p.hasteRuns
	if h == nil || h.seat != seat || st.view == nil || len(st.view.Battlefield.Cards) == 0 {
		return
	}
	cards, n := &st.view.Battlefield.Cards[0], len(st.view.Battlefield.Cards)
	if h.cards == nil {
		h.cards, h.n, h.me, h.opps, h.agg = cards, n, st.me, oppIDs(st), copyAggression(p.agg)
	}
	if h.cards != cards || h.n != n || h.me != st.me || !slices.Equal(h.opps, oppIDs(st)) {
		return
	}
	st.hasteRuns, st.hasteRunsOwner, st.hasteRunsView = h, st, st.view
}

// hasteShared is st's hasteShare when st may read it now: st is the
// state it was attached to, its view is the one it was attached with,
// and the aggression memory has not moved.
func (p *Policy) hasteShared(st *state) *hasteShare {
	h := st.hasteRuns
	if h == nil || st.hasteRunsOwner != st || st.hasteRunsView != st.view || st.noBlock != nil ||
		len(st.view.Battlefield.Cards) != h.n || &st.view.Battlefield.Cards[0] != h.cards ||
		!sameAggression(h.agg, p.agg) {
		return nil
	}
	return h
}

// sharedBase is hasteBase's dry run, from the share when it holds one.
func (p *Policy) sharedBase(st *state) map[string]string {
	h := p.hasteShared(st)
	if h == nil {
		return p.plannedAttack(st, *st.view)
	}
	spare := p.spareMana(st)
	if got, ok := h.base[spare]; ok {
		return got
	}
	got := p.dryRunAttack(st, *st.view, spare, nil)
	if h.base == nil {
		h.base = map[int]map[string]string{}
	}
	h.base[spare] = got
	return got
}

// sharedMoved is plannedAttack on moved, the board with the haste moved
// from host to target, from the share when it holds the answer.
func (p *Policy) sharedMoved(st *state, moved protocol.GameView, target, host string, hostSick bool) map[string]string {
	h := p.hasteShared(st)
	if h == nil {
		return p.plannedAttack(st, moved)
	}
	spare := p.spareMana(st)
	key := target + "|" + host + "|" + strconv.FormatBool(hostSick) + "|" + strconv.Itoa(spare)
	if got, ok := h.moved[key]; ok {
		return got
	}
	got := p.dryRunAttack(st, moved, spare, nil)
	if h.moved == nil {
		h.moved = map[string]map[string]string{}
	}
	h.moved[key] = got
	return got
}

// sharedSplit is judgeEquipSplit, from the share when it holds the answer.
func (p *Policy) sharedSplit(st *state, src, host, target *protocol.CardView) equipSplit {
	h := p.hasteShared(st)
	if h == nil {
		return p.judgeEquipSplit(st, src, host, target)
	}
	key := splitKey(src, target) + "<" + host.InstanceID + "|" + strconv.Itoa(p.spareMana(st))
	if got, ok := h.splits[key]; ok {
		return got
	}
	got := p.judgeEquipSplit(st, src, host, target)
	if h.splits == nil {
		h.splits = map[string]equipSplit{}
	}
	h.splits[key] = got
	return got
}

func oppIDs(st *state) []string {
	out := make([]string, len(st.opps))
	for i, o := range st.opps {
		out[i] = o.ID
		if o.Eliminated {
			out[i] += "!"
		}
	}
	return out
}

func copyAggression(a aggression) aggression {
	a.avoid = maps.Clone(a.avoid)
	return a
}

func sameAggression(a, b aggression) bool {
	return a.focus == b.focus && a.ineffective == b.ineffective && a.turn == b.turn &&
		a.life == b.life && a.attacked == b.attacked && maps.Equal(a.avoid, b.avoid)
}

// baseRun is one metered base run's cost: the estimates it made afresh, and
// whether it went past the budget and was cut.
type baseRun struct {
	work int
	cut  bool
}

// meteredBase is hasteBase's dry run on equipDryRunWork's meter, from the
// share when it holds it: the estimates it made, and whether it was cut. A
// run that is not cut is hasteBase's answer, kept as hasteBase keeps it; a
// cut one is not kept, and no move of the decision reads it.
func (p *Policy) meteredBase(st *state) (work int, cut bool) {
	spare := p.spareMana(st)
	h := p.hasteShared(st)
	if h != nil {
		if r, ok := h.baseRuns[spare]; ok {
			if !r.cut {
				st.hasteBase, st.hasteBaseDone = h.base[spare], true
			}
			return r.work, r.cut
		}
	}
	sent, work, cut := p.dryRunAttackMetered(st, *st.view, spare, nil, equipDryRunWork)
	if h != nil {
		if h.baseRuns == nil {
			h.baseRuns = map[int]baseRun{}
		}
		h.baseRuns[spare] = baseRun{work: work, cut: cut}
		if !cut {
			if h.base == nil {
				h.base = map[int]map[string]string{}
			}
			h.base[spare] = sent
		}
	}
	if !cut {
		st.hasteBase, st.hasteBaseDone = sent, true
	}
	return work, cut
}
