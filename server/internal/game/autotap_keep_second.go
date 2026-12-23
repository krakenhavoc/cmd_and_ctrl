package game

import "github.com/google/uuid"

// autotap_keep_second.go — tap20's audit: #6834's Keep retry for a plan
// that must tap a Keep source (#6690).
//
// #6834 asks the costed planner for a plan with no Keep and no dear
// candidate at all, so when one Keep source is unavoidable a Signet that
// spares a SECOND was never tried: beside Ancient Tomb, Asceticism's
// {1}{G} tapped Lair of the Hydra and Maraleaf Pixie where the Lair funds
// Simic Signet and the Pixie stays untapped (seed 113103 r10). It is
// #7030's shape (lessDearCostedLocked) for Keep sources.
//
// fewerKeepCostedLocked weighs the plan with betterCostedLocked, whose
// climb leaves the plan's sources out one at a time and asks the costed
// planner over every other candidate, and keeps the result only when it
// taps fewer Keep permanents. betterCostedLocked's bounds hold: the same
// cost from the same candidates, nothing dearer by heldThrift, no fewer
// held cards payable, the caller's locks and exclusions kept, and the
// payer carries the plan out on a clone first (planFundsLocked).
// ORDERING ONLY; the affordability probe skips it.
//
// Caller must hold g.mu.
func (g *Game) fewerKeepCostedLocked(p *Player, plan tapPlan, cost ParsedCost, xValue int, excluded map[uuid.UUID]bool, wish *autoTapWish) (tapPlan, bool) {
	if p == nil || len(plan) == 0 {
		return nil, false
	}
	better, ok := g.betterCostedLocked(p, plan, cost, xValue, excluded, wish)
	if !ok || samePlan(better, plan) {
		return nil, false
	}
	costed := netPositiveCosted(gatherSources(g, p.ID, excluded, wish.withoutRestricted(), true))
	all := append(gatherWishedSources(g, p.ID, excluded, wish), costed...)
	if keepPermanentsTapped(better, all) >= keepPermanentsTapped(plan, all) {
		return nil, false
	}
	return better, true
}

// keepPermanentsTapped counts the permanents `plan` taps whose candidate
// is a Keep source (tapSource.Keep).
func keepPermanentsTapped(plan tapPlan, sources []tapSource) int {
	seen := map[uuid.UUID]bool{}
	n := 0
	for _, e := range plan {
		if seen[e.CardID] {
			continue
		}
		seen[e.CardID] = true
		if s, ok := sourceFor(sources, e); ok && s.Keep != keepPlain {
			n++
		}
	}
	return n
}
