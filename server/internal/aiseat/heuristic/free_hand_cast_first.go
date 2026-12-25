package heuristic

import (
	"fmt"
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// free_hand_cast_first.go is Config.FreeHandCastFirst (#7974): a spell
// that lets the bot cast another card in its hand free goes before that
// card.
//
// In judged-9fd6b6f6-1521-s1 the bot had six lands, Rishkar's Expertise
// (draw cards equal to the greatest power among its creatures, then cast a
// spell of mana value 5 or less free) and Stroke of Midnight. It paid for
// Stroke, whose price is higher, and the Expertise stayed in hand. Cast
// first, the Expertise draws three and casts the same Stroke for nothing.
//
// The card declares the cap (free_cast_from_hand_max_mv). The rule changes
// the order only: no price counts the free cast, so nothing is counted
// twice. It applies when
//
//   - the decision casts a card from hand at or under the cap, with no X
//     (cast free, X is 0) and nothing it gives up as a cost;
//   - the spell that frees it is worth casting by itself (PassThreshold);
//   - the turn plan casts nothing else, or casts that spell too.
//
// When the decision is the freeing spell already, HoldUpMana keeps no mana
// for the best of the hold cards it would cast free.

// freeHandCastFirst returns the spell to cast before the decision d, which
// casts a card that spell then casts free.
func (p *Policy) freeHandCastFirst(st *state, moves []legal.Move, d aiseat.Decision, plan []aiseat.PlanMember) (aiseat.Decision, bool) {
	vals := st.generalVals
	if !p.cfg.FreeHandCastFirst || !st.sorcerySpeed || len(vals) != len(moves) || d.Index < 0 || d.Index >= len(moves) {
		return d, false
	}
	m := moves[d.Index]
	cp := decode[castParams](m.Params)
	card := st.freeableFromHand(m, cp)
	if card == nil {
		return d, false
	}
	planned := func(i int) bool {
		return slices.ContainsFunc(plan, func(pm aiseat.PlanMember) bool { return pm.Index == i && !pm.Held })
	}
	casts := 0
	for _, pm := range plan {
		if !pm.Held {
			casts++
		}
	}
	best := -1
	for i, o := range moves {
		if vals[i] <= p.cfg.PassThreshold || best >= 0 && vals[i] <= vals[best] || !planEligible(o) || casts > 1 && !planned(i) {
			continue
		}
		op := decode[castParams](o.Params)
		src := castFaceOf(st.castSource(op.InstanceID), op.Face)
		if src == nil || src.InstanceID == card.InstanceID || src.Unimplemented || src.Purpose == nil ||
			manaValue(card.ManaCost, 0) > src.Purpose.FreeCastFromHandMaxMV {
			continue
		}
		best = i
	}
	if best < 0 {
		return d, false
	}
	return aiseat.Decision{Index: best, Reason: fmt.Sprintf("it casts %s free (+%.2f), then: %s", card.Name, vals[best], d.Reason)}, true
}

// freeableFromHand is the card move m casts from hand, when a free cast
// from hand could cast it the same way: no X, and no cost beyond mana. Nil
// otherwise.
func (st *state) freeableFromHand(m legal.Move, cp castParams) *protocol.CardView {
	if m.Kind != legal.KindCast || !planEligible(m) || cp.FromZone != "" && cp.FromZone != "hand" {
		return nil
	}
	card := castFaceOf(st.castSource(cp.InstanceID), cp.Face)
	if card == nil || card.ManaCost == "" || slices.Contains(manaSymbols(card.ManaCost), "X") {
		return nil
	}
	return card
}

// withoutHandFreed is holds less the best card that the line (indices into
// moves) lets the bot cast free.
func (p *Policy) withoutHandFreed(st *state, moves []legal.Move, line []int, holds []holdCard) []holdCard {
	if !p.cfg.FreeHandCastFirst {
		return holds
	}
	limit := 0
	for _, i := range line {
		if moves[i].Kind != legal.KindCast {
			continue
		}
		cp := decode[castParams](moves[i].Params)
		if src := castFaceOf(st.castSource(cp.InstanceID), cp.Face); src != nil && src.Purpose != nil {
			limit = max(limit, src.Purpose.FreeCastFromHandMaxMV)
		}
	}
	best := -1
	for i, h := range holds {
		// A counterspell has nothing to counter then.
		if h.kind != holdSure || h.rung || h.card.ManaCost == "" || slices.Contains(manaSymbols(h.card.ManaCost), "X") ||
			manaValue(h.card.ManaCost, 0) > limit {
			continue
		}
		if best < 0 || h.value > holds[best].value {
			best = i
		}
	}
	if best < 0 {
		return holds
	}
	id := holds[best].card.InstanceID
	return slices.DeleteFunc(holds, func(h holdCard) bool { return h.card.InstanceID == id })
}
