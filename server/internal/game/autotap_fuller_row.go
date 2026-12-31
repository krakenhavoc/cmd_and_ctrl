package game

import (
	"github.com/google/uuid"
)

// autotap_fuller_row.go — tap130 (#10361): a permanent the plan taps for
// a smaller painless row of its own, where its fuller row pays the
// share a Treasure was cracked for.
//
// Chromatic Lantern gives Ancient Tomb a second mana ability, "{T}: Add
// one mana of any color", beside its own {C}{C} with 2 damage. The
// coloured and generic passes book a permanent once, cheapest tier
// first, so with Thran Dynamo and a Treasure beside them {5} booked the
// Tomb's one painless mana, then found the last mana in the sacrifice
// tier: the Treasure. On the same board without Lantern the Tomb's
// {C}{C} pays and the Treasure stays, which is the tiers' order (life,
// tapSource.Pain, comes before a sacrifice, tapSource.lastResort). The
// later retries keep the first plan because the other one spends life
// the first did not (heldThrift), so a row that only adds an option
// made the payment dearer.
//
// fullerRowForSacrificeLocked re-solves such a plan over the permanents
// it already taps, every row of each, with its unwished sacrifices left
// out. ORDERING ONLY: the same cost from rows of the same permanents, a
// subset of the ones the plan taps, so no held card loses a source; no
// card from hand, energy, once-a-turn ability or other sacrifice is
// spent; the solver's life budget (painBudgetFor) still bounds the
// life; the caller's locks and exclusions stay excluded; and the payer
// carries a changed plan out on a clone first (planFundsLocked).
func (g *Game) fullerRowForSacrificeLocked(controller uuid.UUID, plan tapPlan, cost ParsedCost, xValue int, excluded map[uuid.UUID]bool, wish *autoTapWish) tapPlan {
	if len(plan) == 0 {
		return plan
	}
	sources := gatherWishedSources(g, controller, excluded, wish)
	sacrificed := map[uuid.UUID]bool{}
	booked := map[uuid.UUID]bool{}
	for _, e := range plan {
		if e.Costed {
			return plan
		}
		s, ok := sourceFor(sources, e)
		if !ok {
			return plan
		}
		booked[e.CardID] = true
		if s.lastResort() {
			if s.Wanted {
				return plan
			}
			sacrificed[e.CardID] = true
		}
	}
	if len(sacrificed) == 0 {
		return plan
	}
	// Some permanent the plan keeps is tapped for less than another of
	// its own rows that sacrifices nothing makes.
	under := false
	for _, e := range plan {
		if sacrificed[e.CardID] {
			continue
		}
		s, _ := sourceFor(sources, e)
		for _, o := range sources {
			if o.CardID == e.CardID && o.Ref != e.Ref && !o.lastResort() && len(o.Slots) > len(s.Slots) {
				under = true
			}
		}
	}
	if !under {
		return plan
	}
	only := func(s tapSource) bool {
		if !booked[s.CardID] || sacrificed[s.CardID] {
			return false
		}
		return !s.lastResort() && !s.LeavesHand && !s.FreeOncePerTurn && s.Energy == 0
	}
	rest := keepSources(sources, only)
	sortTapSources(rest)
	alt, ok := g.solveTapPlanLocked(controller, rest, cost, xValue, wish)
	if !ok || plannedPermanents(alt) > plannedPermanents(plan) {
		return plan
	}
	return alt
}
