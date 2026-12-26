package game

import "github.com/google/uuid"

// autotap_twobrid_held.go — tap66 (#8566): a two-mana hybrid pip ({2/R},
// CR 107.4e) paid as {2} to keep a held card payable.
//
// Plains, Plains, Mountain and Island paid {2/R} with the Mountain beside
// a held {W}{R}. The held cards' climb leaves the Mountain out and lets
// the planner pay the pip as {2} with the first two lands it finds, the
// two Plains, which scores no better, so the climb never reaches Plains
// and Island. No single step of the climb gets there, and #7675's
// lessDearTwobridLocked, which does solve the pip as generic, runs only
// when the plan spends a dear source.

// twobridHeldLocked is keepHeldCardsLocked's step before oneMoreTapLocked:
// when `best` leaves a held card unpayable that the untapped board could
// pay for, and `short` has a two-mana hybrid pip, each choice of those
// pips is solved as two generic apiece and climbed for the held cards. A
// plan is taken only when it leaves strictly more held cards payable,
// under the bound #7038's owner decision sets: one permanent more than the
// first plan at most, and nothing dearer than it spent. Between such plans
// the one that taps less wins, then the usual order.
//
// ORDERING ONLY, as the climbs: every plan pays `short` (a {2/R} pip is
// paid by two mana of any type, CR 107.4e), a caller's locks and
// exclusions stay excluded, and the caller carries the plan out on a
// clone first (planFundsLocked).
//
// Caller must hold g.mu.
func (g *Game) twobridHeldLocked(j *heldJudge, controller uuid.UUID, short ParsedCost, excluded map[uuid.UUID]bool, wish *autoTapWish,
	sources []tapSource, best tapPlan, first heldThrift) tapPlan {
	var pips []int
	for i, r := range short.Required {
		if r.isTwobrid() && !r.AnyMana {
			pips = append(pips, i)
		}
	}
	if len(pips) == 0 {
		return best
	}
	score, spent := j.judge(best, sources)
	if score.payable == len(j.held) {
		return best
	}
	if ceiling, _ := j.judge(nil, sources); ceiling.payable <= score.payable {
		return best
	}
	bound := first
	bound.taps++
	bound.rider = max(first.rider, spent.rider)
	floor := score.payable
	order := func(a heldScore, at heldThrift, b heldScore, bt heldThrift) bool {
		if a.payable != b.payable {
			return a.payable > b.payable
		}
		if at.taps != bt.taps {
			return at.taps < bt.taps
		}
		if at.rider != bt.rider {
			return at.rider < bt.rider
		}
		return a.better(b)
	}
	var found tapPlan
	var foundScore heldScore
	var foundThrift heldThrift
	for _, cost := range twobridsAsGeneric(short, pips) {
		alt, ok, _ := g.autoTapWishedDearLocked(controller, cost, 0, excluded, wish)
		if !ok {
			continue
		}
		sc, _ := j.judge(alt, sources)
		alt, _ = g.climbHeldLocked(j, controller, cost, excluded, wish, sources, alt, sc,
			func(_ heldScore, th heldThrift) bool { return th.noDearerThan(bound) }, order)
		sc, th := j.judge(alt, sources)
		if sc.payable <= floor || !th.noDearerThan(bound) {
			continue
		}
		if found == nil || order(sc, th, foundScore, foundThrift) {
			found, foundScore, foundThrift = alt, sc, th
		}
	}
	if found == nil {
		return best
	}
	return found
}
