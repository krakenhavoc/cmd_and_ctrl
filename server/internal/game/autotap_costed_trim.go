package game

import "github.com/google/uuid"

// autotap_costed_trim.go — tap64 (#8546): a costed plan trimmed to its
// own permanents.
//
// betterCostedLocked's climb leaves out one planned permanent at a time
// and lets the costed planner book the cost again over the rest. The
// planner books a costed ability in every plan and takes the first chain
// its order meets, so an alternative can tap as many permanents as the
// plan it replaces and still make more than the cost. Swamp, Twilight
// Mire and Gruul Signet paid {B}{R} beside a Treasure and floated a {G};
// with the Mire left out the planner booked Swamp, Graven Cairns and the
// Signet, which still taps three, so Swamp into Graven Cairns, which pays
// exactly, was never tried. Every alternative also scored the same, so
// nothing preferred the plan that taps fewer permanents.
//
// trimCostedOwnLocked is trimOwnLocked (#7320) for a costed plan: while
// the plan makes more than the cost, it solves over the plan's own
// permanents with one of them left out, and moves to the plan that taps
// fewer permanents, spends nothing the plan does not (heldThrift) and
// scores highest among those.
// The climb trims each alternative before it scores it, and takes a plan
// that scores the same as the best so far when it taps fewer permanents.
//
// ORDERING ONLY, under the climb's bounds: the same cost from a subset of
// the plan's own candidates, the caller's locks and exclusions kept, the
// affordability probe skips it, and the payer carries the plan out on a
// clone first (planFundsLocked). It tries at most heldSearchCap plans.

// trimCostedOwnLocked returns `plan` trimmed while it overshoots, or
// `plan` itself when no trim pays.
//
// Caller must hold g.mu.
func (g *Game) trimCostedOwnLocked(p *Player, cost ParsedCost, xValue int, excluded map[uuid.UUID]bool, wish *autoTapWish,
	all []tapSource, score func(tapPlan) (heldScore, heldThrift), plan tapPlan) tapPlan {
	tries := 0
	for costedOvershoots(plan, all, cost, xValue) && tries < heldSearchCap {
		_, spent := score(plan)
		// Every candidate the plan does not tap stays out of each solve.
		only := make(map[uuid.UUID]bool, len(excluded)+len(all))
		for id, full := range excluded {
			only[id] = full
		}
		for _, s := range all {
			if _, named := only[s.CardID]; !named && !plan.hasCard(s.CardID) {
				only[s.CardID] = true
			}
		}
		var next tapPlan
		var nextScore heldScore
		seen := map[uuid.UUID]bool{}
		for _, e := range plan {
			if seen[e.CardID] || tries >= heldSearchCap {
				continue
			}
			seen[e.CardID] = true
			// A permanent the cast sacrifices (ADR 0135 §4) leaves anyway.
			if _, named := excluded[e.CardID]; named {
				continue
			}
			tries++
			only[e.CardID] = true
			alt, ok := g.autoTapCostedLocked(p, cost, xValue, only, wish)
			delete(only, e.CardID)
			if !ok || plannedPermanents(alt) >= plannedPermanents(plan) {
				continue
			}
			sc, th := score(alt)
			if !th.noDearerThan(spent) {
				continue
			}
			if next == nil || sc.better(nextScore) {
				next, nextScore = alt, sc
			}
		}
		if next == nil {
			break
		}
		plan = next
	}
	return plan
}

// costedTrimBetter reports whether `alt`, scored `sc`, should replace
// `best`, scored `bestScore`: it scores higher, or it scores the same and
// taps fewer permanents (tap64, #8546).
func costedTrimBetter(sc heldScore, alt tapPlan, bestScore heldScore, best tapPlan) bool {
	if sc.better(bestScore) {
		return true
	}
	return !bestScore.better(sc) && plannedPermanents(alt) < plannedPermanents(best)
}
