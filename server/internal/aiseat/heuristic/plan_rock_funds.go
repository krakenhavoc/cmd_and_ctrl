package heuristic

import "math/bits"

// plan_rock_funds.go is Config.PlanRockFundsSet (#7484, judged46).
//
// A mana rock with no open deficit is priced below zero on purpose
// (§2's late rock: its mana reaches nothing the hand wants). The turn
// plan (plan.go, §3) adds up its members' prices, so a set holding
// such a rock was worth less than its other members alone, even when
// the rock's mana pays for one of them this turn. judged-1f906a25-1648-s3:
// two Swamps, a Mountain and Commander's Sphere open, Arcane Signet
// (-0.20) and Vihaan, Goldwaker (+4.15) in hand. The Signet off the two
// Swamps, then Vihaan off the Mountain, the Sphere and the Signet, casts
// both; the bot cast Vihaan alone and left one Swamp and the Signet.
//
// With the switch, in a pair the bot can pay for only with the rock's
// mana, the rock counts at fundingRockPrice instead: a mana permanent
// is never worthless (as idleRock says, rocknow.go), and here it is
// what lets the turn cast both. The test is the order: the pair is paid
// with the rock in §4's place (mana first) and not with the rock moved
// after the other cast, so casting the other first strands it. A pair
// the bot can pay for either way keeps the rock's late price, and the
// other cast goes first as before.
//
// Only a pair is lifted: the rock and one other cast, not a sweep. In a
// longer set the rock-first order holds the set's main cast back behind
// two or more steps of the model, and the strength suite's judges
// wanted that cast first: Sai, Master Thopterist before the rocks that
// make its Thopters (judged-01c1059e-1681-s0), Treasure Cruise's draw
// before Orzhov Signet and Mind Stone (judged-078ef0df-2808-s0), The
// Great Henge and Damn before Arcane Signet (judged-9172e694-1436-s0,
// judged-c80ebc5e-1201-s2). A declared sweep goes before a rock as it
// goes before any permanent the plan adds (§4): Olivia's Wrath before
// Commander's Sphere (counted-sweep-fbc17cbd-1627-s1). The other cast
// adds no mana itself, and is no instant §5 may hold for the end step:
// Talisman of Curiosity does not go before Harrow
// (harrow-sacrifices-the-tapped-land).

// fundingRockPrice is what a late rock counts for inside a set its mana
// helps pay for: above LeftoverThreshold's 0, so the set beats its
// other members alone (a tie goes to the smaller set, §3), and far
// below any cast worth making, so it never displaces one.
const fundingRockPrice = 0.10

// rockFundsLift is what PlanRockFundsSet adds to the value of the pair
// in mask: when neither member is a sweep and one is a spell that adds
// no mana and is not held for the end step, and the other is a mana
// source priced below fundingRockPrice with no ramp premium that the
// pair can be paid with in §4's order but not with it moved last, the
// difference between fundingRockPrice and the source's price. 0 when
// the switch is off.
func (p *Policy) rockFundsLift(s setSearch, mask uint, scratch []manaUnit) float64 {
	if !p.cfg.PlanRockFundsSet || bits.OnesCount(mask) != 2 {
		return 0
	}
	cands := s.cands
	var other *planCandidate
	for i, c := range cands {
		if mask&(1<<i) == 0 {
			continue
		}
		if c.sweep {
			return 0
		}
		if c.value >= fundingRockPrice || c.premium > 0 || c.baseClass != 0 {
			other = c
		}
	}
	// The other cast is a spell the rock pays for: not mana itself (two
	// sources are §4's own order) and not an instant §5 may hold.
	if other == nil || other.baseClass == 0 || other.instant {
		return 0
	}
	var lift float64
	checked := false
	for i, c := range cands {
		if mask&(1<<i) == 0 || c.value >= fundingRockPrice || c.premium > 0 || c.baseClass != 0 || fundingAdds(c) == 0 {
			continue
		}
		if !checked {
			if !planFeasible(s.base, cands, identityOrder(len(cands)), mask, scratch) {
				return 0
			}
			checked = true
		}
		if planFeasible(s.base, cands, lastOrder(len(cands), i), mask, scratch) {
			continue
		}
		lift += fundingRockPrice - c.value
	}
	return lift
}

// lastOrder is §4's order with candidate i moved after every other.
func lastOrder(n, i int) []int {
	order := make([]int, 0, n)
	for k := 0; k < n; k++ {
		if k != i {
			order = append(order, k)
		}
	}
	return append(order, i)
}

// fundingAdds is the mana c adds this turn once it resolves, net of
// what a filter takes in.
func fundingAdds(c *planCandidate) int {
	n := 0
	for _, a := range c.adds {
		if k := a.net(); k > 0 {
			n += k
		}
	}
	return n
}
