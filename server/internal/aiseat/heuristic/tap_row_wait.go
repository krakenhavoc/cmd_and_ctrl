package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// tap_row_wait.go is Config.TapRowKeepsHeldTapRow (#8428, data105): a
// {T} row is not taken now while a {T} row of the same permanent worth
// more waits for a later window.
//
// decideGeneral sets a move aside when its window is later: a row held
// for the main phase (waitmain.go's activationWaitsForMain) or for a
// later window (activation_wait.go and its siblings, heldAct). The take
// is then the best move that is not set aside. Nothing compared the two
// when both are rows of one permanent that each cost {T}: taking the
// cheaper row taps the permanent, and the row that waited is gone with it.
//
// Seed 10520401 (m3c-creative-energy's T4 table), round 14, seat 3
// (blc-animated-army), its own upkeep: Endbringer's "{C}, {T}: Target
// creature can't attack or block this turn" at Drakuseth, Maw of Flames
// (+13.23) waited for the main phase, and the take was the same
// Endbringer's "{T}: deal 1 damage to any target" at a player (+3.90).
// Endbringer untaps only in other players' untap steps, so the lockdown
// was lost for the turn.
//
// With the switch on, such a take is dropped: the bot passes for the
// row that waited, and in the later window the two rows are weighed
// against each other again.

// tapRowSource is the permanent a {T} row of move m taps: its source,
// when m is an activation whose row costs {T}. Empty otherwise.
func (st *state) tapRowSource(m legal.Move) string {
	if m.Kind != legal.KindActivate {
		return ""
	}
	cp := decode[activateParams](m.Params)
	src := st.bf[cp.SourceCardID]
	if src == nil || src.Controller != st.me {
		return ""
	}
	row := activatedRow(src, cp.AbilityIndex)
	if row == nil || !row.TapCost {
		return ""
	}
	return cp.SourceCardID
}

// takeTapsWaitingRow reports whether take, a {T} row, taps the source of
// a {T} row set aside for a later window (waited or held) that is worth
// more than takeVal.
func (p *Policy) takeTapsWaitingRow(st *state, moves []legal.Move, take int, takeVal float64, waiting []int, waitVals []float64) bool {
	if !p.cfg.TapRowKeepsHeldTapRow || take < 0 {
		return false
	}
	src := st.tapRowSource(moves[take])
	if src == "" {
		return false
	}
	for k, w := range waiting {
		if w < 0 || w == take || waitVals[k] <= takeVal {
			continue
		}
		if st.tapRowSource(moves[w]) == src {
			return true
		}
	}
	return false
}
