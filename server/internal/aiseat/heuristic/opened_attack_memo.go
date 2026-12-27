package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// opened_attack_memo.go — #8623: the attack a pick opens, priced once.
//
// Held instant removal is asked at every window whether its pick opens the
// bot's attack (removalOpens), once by keepsAnswer and once by
// holdsRemovalUnless, for every move that carries it, and each ask prices
// the bot's whole swing twice and looks for the kill twice. With Beast
// Within in hand beside 130 permanents (wide table 1, seed 1064) that was
// most of a decision, and a run of triggers resolving one at a time asked
// for a decision after each.
//
// The swing without the pick is the same for every pick at one seat, and
// the whole answer is the same for every move that names the same pick.
// Both hang off crackMemoState, so they are dropped with it when the board
// or the bot's life moves. What they read besides is in openedInputs, and
// a state in the middle of pricing something else remembers nothing.

// openedInputs is what the attack reads of a state that crackMemoInputs
// does not name.
type openedInputs struct {
	p      *Policy
	step   string
	myMana int
}

// openedBaseEntry is one remembered swing with every blocker able to block.
type openedBaseEntry struct {
	in    openedInputs
	def   SeatEval
	swing float64
	// kills is lethalPushAs's answer once killsDone is set.
	kills, killsDone bool
}

// openedEntry is one remembered openedAttack answer.
type openedEntry struct {
	in            openedInputs
	picks         []*protocol.CardView
	overElsewhere bool
	gain          float64
}

// openedMemo is st's memory for the attack a pick opens, and the inputs an
// entry must match; nil when st must not remember.
func (p *Policy) openedMemo(st *state) (*crackMemoState, openedInputs) {
	if st.heldPricing || st.targetsStay || st.pricedAfterCombat || st.drawAtEndStep ||
		st.altPaid != nil || st.searchPicked != nil {
		return nil, openedInputs{}
	}
	return st.crackMemo(), openedInputs{p: p, step: st.step, myMana: st.myMana}
}

// openedBase is the remembered swing at def, made when it is new; nil when
// st must not remember.
func (p *Policy) openedBase(st *state, def *SeatEval) *openedBaseEntry {
	m, in := p.openedMemo(st)
	if m == nil {
		return nil
	}
	for _, e := range m.openedBases {
		if e.in == in && e.def == *def {
			return e
		}
	}
	e := &openedBaseEntry{in: in, def: *def, swing: p.swingAt(st, def)}
	m.openedBases = append(m.openedBases, e)
	return e
}

// swingAtNow is swingAt on the board as it is, from st's memory when it
// holds it.
func (p *Policy) swingAtNow(st *state, def *SeatEval) float64 {
	if e := p.openedBase(st, def); e != nil {
		return e.swing
	}
	return p.swingAt(st, def)
}

// openedKills is lethalPushAs on the board as it is, from st's memory
// when it holds it.
func (p *Policy) openedKills(st *state, def *SeatEval) bool {
	e := p.openedBase(st, def)
	if e == nil {
		return p.lethalPushAs(st, def, nil)
	}
	if !e.killsDone {
		e.kills, e.killsDone = p.lethalPushAs(st, def, nil), true
	}
	return e.kills
}

// openedAttack is openedAttackNow, from st's memory when it holds it.
func (p *Policy) openedAttack(st *state, picks []*protocol.CardView, overElsewhere bool) float64 {
	if len(picks) == 0 || !st.myTurn {
		return 0
	}
	m, in := p.openedMemo(st)
	if m == nil {
		return p.openedAttackNow(st, picks, overElsewhere)
	}
	for i := range m.opened {
		if e := &m.opened[i]; e.in == in && e.overElsewhere == overElsewhere && slices.Equal(e.picks, picks) {
			return e.gain
		}
	}
	gain := p.openedAttackNow(st, picks, overElsewhere)
	m.opened = append(m.opened, openedEntry{in: in, picks: slices.Clone(picks), overElsewhere: overElsewhere, gain: gain})
	return gain
}
