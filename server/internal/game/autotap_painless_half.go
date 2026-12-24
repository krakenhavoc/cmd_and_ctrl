package game

import (
	"github.com/google/uuid"
)

// autotap_painless_half.go — #7919 (tap35): a permanent whose coloured mana costs
// life and whose {C} does not (a painland, a Talisman, Grand Coliseum,
// Tarnished Citadel) pays with its {C} when another source the same plan
// spends anyway can make the colour.
//
// The coloured pass takes the first source that fits each pip, and both
// halves of such a permanent are candidates of their own. Beside a second
// source that costs as much (City of Brass, Mana Confluence) or one ranked
// below the pain tier (a Treasure), it books the painful half for the
// colour and leaves the generic to the other source. Talisman of Impulse
// and City of Brass then pay {1}{G} for 2 life where 1 pays (the City's
// {G}, the Talisman's {C}), and Tarnished Citadel and two Treasures pay
// {2}{R} for 3 where a Treasure's {R} pays it for none.
//
// So once a plan is made, each permanent it taps for a painful ability
// that also has a painless one is tried on the painless one, the cost
// solved again from the abilities the plan books for its other
// permanents. ORDERING ONLY: the same permanents are tapped and
// sacrificed, each other one for the ability the plan booked, so no
// more Treasures, cards, energy or once-a-turn abilities are spent and
// the held cards are left the same sources; only the life goes down. A
// caller's locks and exclusions stay excluded, and the payer's clone check
// (planFundsLocked) still decides whether the plan funds the cost.

// painlessHalfLocked is `plan`, which pays `cost` for `controller`, with
// each permanent it taps for a painful mana ability moved onto that
// permanent's painless one where the plan's other bookings still pay.
//
// Caller must hold g.mu.
func (g *Game) painlessHalfLocked(controller uuid.UUID, plan tapPlan, cost ParsedCost, xValue int, excluded map[uuid.UUID]bool, wish *autoTapWish) tapPlan {
	if len(plan) < 2 {
		return plan
	}
	for _, e := range plan {
		if e.Costed || e.Prefer != "" || len(e.TriggerColors) > 0 {
			return plan
		}
	}
	sources := gatherWishedSources(g, controller, excluded, wish)
	cost = cost.unfolded()
	for k := 0; k < len(plan); k++ {
		e := plan[k]
		s, ok := sourceFor(sources, e)
		if !ok || s.Ref != e.Ref || s.Pain == 0 {
			continue
		}
		half, ok := painlessHalf(sources, s)
		if !ok {
			continue
		}
		refs := make(map[uuid.UUID]string, len(plan))
		for _, f := range plan {
			refs[f.CardID] = f.Ref
		}
		refs[e.CardID] = half.Ref
		only := func(c tapSource) bool {
			ref, booked := refs[c.CardID]
			return booked && ref == c.Ref
		}
		kept := keepSources(sources, only)
		sortTapSources(kept)
		alt, ok := g.solveTapPlanPassLocked(controller, kept, cost, xValue, wish, false)
		if !ok || plannedPermanents(alt) != plannedPermanents(plan) || planPain(alt, sources) >= planPain(plan, sources) {
			continue
		}
		plan = alt
		k = -1 // the bookings moved: try every painful entry again
	}
	return plan
}

// painlessHalf is the candidate of `s`'s permanent that makes the same
// amount of mana as `s` for nothing but the same tap: no life, energy,
// sacrifice or mana, and no rider of its own.
func painlessHalf(sources []tapSource, s tapSource) (tapSource, bool) {
	for _, c := range sources {
		if c.CardID != s.CardID || c.Ref == s.Ref {
			continue
		}
		if c.Pain != 0 || c.costTier() != 0 || c.lastResort() || c.LeavesHand || c.FreeOncePerTurn {
			continue
		}
		if c.Taps != s.Taps || c.Sacrifices != s.Sacrifices || c.Cost.Generic > 0 || len(c.Cost.Required) > 0 {
			continue
		}
		if c.ownSlots() != s.ownSlots() || c.TriggerSlots != 0 || s.TriggerSlots != 0 || c.RiderRank != s.RiderRank {
			continue
		}
		return c, true
	}
	return tapSource{}, false
}

// planPain is the life the candidates `plan` books spend.
func planPain(plan tapPlan, sources []tapSource) int {
	n := 0
	for _, e := range plan {
		for _, s := range sources {
			if s.CardID == e.CardID && s.Ref == e.Ref {
				n += s.Pain
				break
			}
		}
	}
	return n
}
