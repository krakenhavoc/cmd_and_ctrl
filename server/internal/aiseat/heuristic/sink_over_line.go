package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// sink_over_line.go is judged145's extension of Config.KillSinkFirst
// (#7848, kill_sink.go): in the bot's own main phase, a mana sink worth
// more than the whole line the decision starts goes first when that line
// would leave it unpayable.
//
// SinkManaLast (mana_sink.go, #4559) leaves a sink out of the best single
// move, so the turn plan is weighed against the best development, and
// takes it only when nothing else clears its bar: a sink spends what the
// casts leave. KillSinkFirst lifts that for a sink priced at a kill of a
// seat. A sink whose one activation is worth more than every cast the
// turn makes is the same case below the kill: taken last, the casts
// spend its mana and it never happens. In judged145's heads-up game
// 14510102 (round 6, seq 596) Zacama, Primal Calamity's "{2}{R}: 3
// damage to target creature" at the opponent's 3/3 commander Bello was
// priced +10.00, and the bot cast Otepec Huntmaster and then Pantlaza
// (a plan of +6.88) with the eight lands Zacama had just untapped. The
// ping was never made; its mana went to Pantlaza. In 14510101 (turns 5
// and 6, round 3) Bronzebeak Foragers' "{X}{W}: put the exiled Karn, the Great
// Creator into its owner's graveyard" (+6.80) lost twice the same way,
// to plans of +7.77 and +5.38, and was never activated.
//
// So, with the switch on, when the decision d in the bot's own main phase
// with an empty stack is a cast or an activation (a land drop is left
// alone), the best sink on offer is taken in its place when
//   - it clears the window's bar by more than the line is worth: the
//     line is d, or the casts this turn of the plan it starts, and its
//     worth is their prices together;
//   - and the line, paid in order with the mana its members add
//     (lineLeaves, as holdUp reads a hold), leaves the sink's mana
//     short. A line the model can't pay from the mana there is now spends
//     it all. A sink the line leaves payable is still the casts'
//     leftover, as #4559 has it: Arcane Signet leaves Syr Konrad's
//     {1}{B} mill its mana (idle-rock-3be38077-1794-s0).
//
// A sink that saves the bot's life (#9177) or waits for the stack is not
// one here. The sink's own price and bar are unchanged; the window after
// it plans what is left of the turn again.

// sinkOverLine returns the sink to take in d's place, and true, or false
// to keep d.
func (p *Policy) sinkOverLine(st *state, moves []legal.Move, d aiseat.Decision, plan []aiseat.PlanMember) (aiseat.Decision, bool) {
	vals := st.generalVals
	if !p.cfg.KillSinkFirst || !p.cfg.SinkManaLast || !st.sorcerySpeed || !st.myTurn || len(st.view.StackItems) > 0 ||
		len(vals) != len(moves) || d.Index < 0 || d.Index >= len(moves) {
		return d, false
	}
	if k := moves[d.Index].Kind; k != legal.KindCast && k != legal.KindActivate {
		return d, false
	}
	line := []int{d.Index}
	if len(plan) > 0 {
		line = line[:0]
		for _, pm := range plan {
			if !pm.Held && pm.Index >= 0 && pm.Index < len(moves) {
				line = append(line, pm.Index)
			}
		}
	}
	for _, i := range line {
		if p.manaSink(st, moves[i]) {
			// The line is a sink already.
			return d, false
		}
	}
	lineCands, lineVal, ok := p.lineCandidates(st, moves, vals, line)
	if !ok || len(lineCands) == 0 {
		return d, false
	}
	sink := -1
	for i, m := range moves {
		v := vals[i]
		if v <= lineVal+p.cfg.PassThreshold || (sink >= 0 && v <= vals[sink]) {
			continue
		}
		if !p.manaSink(st, m) || p.lifeRowSave(st, m) || p.sinkWaitsForStack(st, m) {
			continue
		}
		sink = i
	}
	if sink < 0 {
		return d, false
	}
	sc, ok := p.sinkCost(st, moves[sink])
	if !ok || sc.total() == 0 {
		return d, false
	}
	base := st.manaAvailable(p.manaModel(st))
	if !canPay(base, sc) {
		return d, false
	}
	lineBase := base
	if skip := p.lineTappedSources(st, moves, line); len(skip) > 0 {
		lineBase = p.manaWithout(st, skip)
	}
	hc := &planCandidate{index: sink, move: moves[sink], value: vals[sink], cost: sc, instant: true, annotated: true, class: 3, baseClass: 3}
	if p.holdLineLeaves(lineBase, lineCands, hc) {
		// The line leaves the sink's mana: it is the casts' leftover.
		return d, false
	}
	return aiseat.Decision{Index: sink, Reason: fmt.Sprintf("sink before the casts: %s (+%.2f) over %s", moves[sink].Label, vals[sink], d.Reason)}, true
}
