package heuristic

import (
	"fmt"
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counter_wary_queue.go is Config.CounterWaitCountsQueue (#8459): ADR
// 0246's wait test counts the key spells queued behind one another.
//
// counterWary's wait test prices a key spell a turn later at
// counterWaitShare of its value, as if next turn's mana were free for it.
// With two key spells in hand that both wait, and next turn's mana paying
// only one, the other waits two turns. In data108's seed 10810302, round
// 6, heuristic2 (`lcc-explorers-of-the-deep`) held Zegana, Utopian
// Speaker ({2}{G}{U}, +5.37) and Mist Dancer ({4}{U}, +6.71) with five
// lands open, both "for a later turn", at a 48% risk from one seat. #8142
// skipped Zegana as Mist Dancer's bait because it would wait itself, so
// the turn ended with the mana unused. Zegana came down a turn later and
// Mist Dancer two turns later.
//
// With the switch on, when the decision is a key spell that waits with
// nothing else to cast, and another key spell payable now would wait
// too, and the bot's mana next turn (one more land) can't pay the two
// cheapest of them, the lowest-priced of them meets the wait test with
// its two-turn value: counterWaitShare² of it, at a quarter of the risk.
// If casting now is worth more, it is cast, as the others' bait, and the
// decision's key spell waits as before. A key spell payable now that
// would not wait at all is cast instead of the pass. Off (the baseline
// and the arena's `heuristic-without:CounterWaitCountsQueue`) every key
// spell meets the one-turn test alone.

// counterQueueCast is the cast the switch makes in place of counterWary's
// pass: d is the waiting key spell's move, card its card, cost its mana
// and why the reason's risk clause.
func (p *Policy) counterQueueCast(st *state, moves []legal.Move, d int, card *protocol.CardView, cost int, why string) (aiseat.Decision, bool) {
	if !p.cfg.CounterWaitCountsQueue || len(st.generalVals) != len(moves) {
		return aiseat.Decision{}, false
	}
	vals := st.generalVals
	type queued struct {
		idx       int
		card      *protocol.CardView
		cost      int
		risk      float64
		commander bool
	}
	var waiting []queued
	cheapest := -1
	for j := range moves {
		if j == d || moves[j].Kind != legal.KindCast || !planEligible(moves[j]) || vals[j] <= p.cfg.PassThreshold {
			continue
		}
		jk, jcp, jcost, key := st.counterKeySpell(moves[j], vals[j])
		if !key || jk.InstanceID == card.InstanceID {
			continue
		}
		commander := jcp.FromZone == "command"
		jr, _ := p.counterRiskFor(st, jk)
		if !p.keyWouldWait(st, jk, jr, vals[j], commander) {
			// It would be cast as the decision: better than the pass.
			return aiseat.Decision{Index: j, Reason: fmt.Sprintf("hold %s, %s: %s, which would not wait (+%.2f)", card.Name, why, moves[j].Label, vals[j])}, true
		}
		if cheapest < 0 || jcost < cheapest {
			cheapest = jcost
		}
		if k := slices.IndexFunc(waiting, func(w queued) bool { return w.card.InstanceID == jk.InstanceID }); k >= 0 && p.cfg.BaitHoldsWholeCard {
			// #8720 (counter_wary_card.go): a card queues once, as its
			// best-priced cast.
			if vals[j] > vals[waiting[k].idx] {
				waiting[k] = queued{idx: j, card: jk, cost: jcost, risk: jr, commander: commander}
			}
			continue
		}
		waiting = append(waiting, queued{idx: j, card: jk, cost: jcost, risk: jr, commander: commander})
	}
	if len(waiting) == 0 {
		return aiseat.Decision{}, false
	}
	low := waiting[0]
	for _, w := range waiting[1:] {
		if vals[w.idx] < vals[low.idx] {
			low = w
		}
	}
	if st.myMana+1 >= cost+cheapest {
		// Next turn pays for two of them.
		return p.counterPairBait(st, moves, d, card, low.idx, why)
	}
	if vals[low.idx] > vals[d] {
		// The decision's key spell is the lesser: it keeps counterWary's
		// one-turn test, and its pass.
		return aiseat.Decision{}, false
	}
	now, later := counterQueuedWait(p, low.risk, vals[low.idx], low.commander)
	if later >= now {
		return aiseat.Decision{}, false
	}
	p.noteCounterWait(st, card.Name)
	return aiseat.Decision{Index: low.idx, Reason: fmt.Sprintf("hold %s, %s: %s now, it would wait two turns behind it (+%.2f now, +%.2f two turns later)", card.Name, why, moves[low.idx].Label, now, later)}, true
}

// counterQueuedWait is counterWaitTest for a key spell that would wait two
// turns: its value now, and two turns later at a quarter of the risk.
func counterQueuedWait(p *Policy, risk, v float64, commander bool) (now, later float64) {
	now, _, _ = p.counterWaitTest(risk, v, commander)
	share := counterWaitRiskShare * counterWaitRiskShare
	later = counterWaitShare * counterWaitShare * v * (1 - risk*share)
	return now, later
}

// counterPairBait is Config.CounterWaitBaitsPair (#8650): the decision's
// key spell and the key spell low both wait, and next turn's mana pays for
// both. Next turn the table's risk is the same, so one of them is cast
// into it first either way, and the wait buys nothing but a turn of mana
// spent on nothing. The lesser of the two by price is cast now as the
// other's bait; the other waits.
//
// In bot213's seed 213003 (turn 11) heuristic1 (esper-control) held Sun
// Titan (+2.47 now at 68%) and Y'shtola, Night's Blessed (+4.84, six with
// one tax) with 11 lands: each would wait alone, 12 mana next turn pays
// for both, so both waited and 11 mana went unused.
func (p *Policy) counterPairBait(st *state, moves []legal.Move, d int, card *protocol.CardView, low int, why string) (aiseat.Decision, bool) {
	if !p.cfg.CounterWaitBaitsPair {
		return aiseat.Decision{}, false
	}
	vals := st.generalVals
	if vals[low] > vals[d] {
		lk, _, _, _ := st.counterKeySpell(moves[low], vals[low])
		other := moves[low].Label
		if lk != nil {
			other = lk.Name
		}
		p.noteCounterWait(st, other)
		return aiseat.Decision{Index: d, Reason: fmt.Sprintf("bait before %s, %s: next turn pays for both, so %s goes now (+%.2f)", other, why, moves[d].Label, vals[d])}, true
	}
	p.noteCounterWait(st, card.Name)
	return aiseat.Decision{Index: low, Reason: fmt.Sprintf("hold %s, %s: next turn pays for both, so %s goes now as its bait (+%.2f)", card.Name, why, moves[low].Label, vals[low])}, true
}
