package heuristic

import (
	"context"
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// enter_steal_x.go is Config.StealAtCheapestX (#8259): an enters steal
// whose target is bounded by the announced X ("target artifact with mana
// value X or less", Thieving Skydiver kicked) is cast for the X that what
// it takes needs, not for all the bot's mana.
//
// The enumerator announces the largest X the mana pays, so the bot could
// kick the Skydiver for X=6 or not at all: a Sol Ring cost it six mana.
// The switch does four things, for any card that declares
// `enters_steals_up_to_x`, on the card or on its kicker:
//
//   - stealXs names the X values worth announcing (Policy.XOffer): each
//     one that takes something better than every smaller X does.
//   - stealXWaste charges a cast for the X beyond the smallest that takes
//     as much, so of two casts that take the same permanent the cheaper is
//     priced higher. It only breaks that tie: a bigger X that takes a
//     better permanent keeps its price.
//   - stealXPlan lets the turn plan cast the card kicked, at each X on
//     offer. A kicked cast names an optional cost, which nonManaCastKeys
//     keeps out of the plan, so the plan knew only the unkicked cast and
//     could prefer it, beside another spell, to a steal that leaves the
//     mana for the same spell.
//   - stolenMana tells the plan the mana of a stolen rock. The plan shares
//     one ramp premium among a set by the mana its members add, so a thief
//     that adds none lost the premium of the Sol Ring it takes, and an
//     unkicked cast beside another spell looked as good.
//
// The trigger picks its target after X is fixed (CR 603.3d), among what is
// there then, so each X is priced by the best permanent it could take now
// and by nothing it can't.

// stealXWasteWeight is what each mana of an X that takes nothing more
// costs the cast. It is a tie-break, not a price of mana: smaller than any
// difference between two permanents' values.
const stealXWasteWeight = 0.01

// stealXBounded is the X-bounded enters steal a cast of card makes, nil
// when it makes none or the switch is off.
func (p *Policy) stealXBounded(card *protocol.CardView, kicked bool) *protocol.PurposeView {
	if !p.cfg.StealAtCheapestX || !p.cfg.PriceEnterSteals {
		return nil
	}
	if pp := enterStealPurpose(card, kicked); pp != nil && pp.EntersStealsUpToX {
		return pp
	}
	return nil
}

// stealXs is the X values in lo..hi at which the X-bounded enters steal of
// a cast cp of card takes something better than at every smaller X in the
// range, ascending.
func (p *Policy) stealXs(st *state, card *protocol.CardView, cp castParams, lo, hi int) []int {
	pp := p.stealXBounded(card, len(cp.OptionalCosts) > 0)
	if pp == nil || st.view == nil || lo > hi {
		return nil
	}
	kinds := strings.Split(pp.EntersSteals, ",")
	xs := []int{lo}
	for i := range st.view.Battlefield.Cards {
		t := &st.view.Battlefield.Cards[i]
		if x := manaValue(t.ManaCost, 0); x > lo && x <= hi && t.Controller != st.me && anyType(t, kinds) {
			xs = append(xs, x)
		}
	}
	slices.Sort(xs)
	var out []int
	best := 0.0
	for _, x := range slices.Compact(xs) {
		cp.XValue = x
		if v := p.entersStealsValue(st, card, cp); v > best+planEpsilon {
			best, out = v, append(out, x)
		}
	}
	return out
}

// stealXWaste is the charge on cast m of card for the X it announces past
// the smallest that takes as much. Zero when m's X is not open: then there
// is no smaller X to announce.
func (p *Policy) stealXWaste(st *state, m legal.Move, card *protocol.CardView, cp castParams) float64 {
	if cp.XValue <= 0 || m.Value == nil || m.Value.Kind != legal.ValueX || m.Value.Min == nil {
		return 0
	}
	xs := p.stealXs(st, card, cp, *m.Value.Min, cp.XValue)
	if len(xs) == 0 {
		return 0
	}
	if p.cfg.FloatingManaIsFree {
		// #10089 (payment_float.go): an X paid with mana the smaller X's
		// payment floats and loses costs nothing more.
		return stealXWasteWeight * float64(p.xSpentPast(st, m, card, cp, xs[len(xs)-1]))
	}
	return stealXWasteWeight * float64(cp.XValue-xs[len(xs)-1])
}

// stolenMana is the mana a turn the permanent an X-bounded thief takes
// makes, for the plan's shared ramp premium (rankCandidates).
func (p *Policy) stolenMana(st *state, card *protocol.CardView, cp castParams) int {
	if p.stealXBounded(card, len(cp.OptionalCosts) > 0) == nil {
		return 0
	}
	t, _ := p.bestEnterSteal(st, card, cp)
	if t == nil {
		return 0
	}
	return repeatableMana(t)
}

// stealXAlts is, for each card on offer with an X-bounded enters steal,
// every cast that steals and costs only mana, as plan candidates in move
// order.
func (p *Policy) stealXAlts(st *state, moves []legal.Move, vals []float64) []*planCandidate {
	var out []*planCandidate
	for i := range moves {
		m := moves[i]
		if m.Kind != legal.KindCast {
			continue
		}
		cp := decode[castParams](m.Params)
		card := st.castSource(cp.InstanceID)
		if p.stealXBounded(card, len(cp.OptionalCosts) > 0) == nil {
			continue
		}
		if plain, ok := withoutParam(m, "optional_costs"); !ok || !planEligible(plain) {
			// Another cost beside the mana, a second kicker's included.
			continue
		}
		if cost, ok := st.planCastCost(m, card, cp); ok {
			out = append(out, &planCandidate{index: i, move: m, card: card, value: vals[i], cost: cost})
		}
	}
	return out
}

// stealXPlan is planTurn's search again with each stealing cast of an
// X-bounded thief in place of its own candidate (planWithAlts).
func (p *Policy) stealXPlan(ctx context.Context, st *state, moves []legal.Move, vals []float64, best turnPlan, ok bool) (turnPlan, bool) {
	if !p.cfg.StealAtCheapestX {
		return best, ok
	}
	return p.planWithAlts(ctx, st, moves, vals, p.stealXAlts(st, moves, vals), best, ok)
}
