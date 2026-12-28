package game

import "github.com/google/uuid"

// autotap_optional_best.go — how many times the auto-tapper can pay
// each optional additional cost (#7760).
//
// The cast's cost picker lists the optional costs ADR 0073 announces
// with the spell: kicker, multikicker, buyback, entwine, replicate. It
// greyed a row only when the cost's non-mana part could not be paid
// (energy, life, a sacrifice with nothing to sacrifice), so a kicker
// the untapped sources could not fund looked the same as one they
// could, and a multikicker stepper climbed to its printed cap (20 for
// Primitive Justice) whatever the board paid for. The X picker had the
// same gap and got the same answer (#7578, AutoTapLargestX).
//
// AutoTapLargestOptionalPayments asks the planner the payment itself
// uses. For each optional cost with a mana part it prices the cast with
// that cost paid 0, 1, 2, … times, the other announced choices held as
// they are, and stops at the first count the plan cannot fund. It is a
// hint for the picker and nothing else: the player may still announce
// any count, and the cast is priced and paid as before.
//
// A count that announces a kicker {X} with a floor is priced at X no
// lower than that floor (#9664), the least the announce gate accepts.

// optionalBestScan bounds the count scanned for one cost. Every printed
// multikicker that is unbounded is declared with a Repeat of 20.
const optionalBestScan = 20

// AutoTapLargestOptionalPayments maps each optional cost index of
// `card`, cast by `controller` with `params`, whose cost has a mana
// part, to the largest number of payments of it, up to its
// MaxPayments, at which the auto-tapper funds the cast. The other
// optional costs keep the counts params announces, except a cost in the
// same exclusive group as the one scanned, which is dropped (one
// announcement pays at most one of a group). An index is left out when the cast
// cannot be funded even without it. `phyrexian` is the announced number
// of Phyrexian symbols paid with life, struck as the preview strikes
// them. Read-only.
func (g *Game) AutoTapLargestOptionalPayments(
	controller uuid.UUID,
	card Card,
	params CastSpellParams,
	excluded map[uuid.UUID]bool,
	phyrexian int,
) map[int]int {
	out := map[int]int{}
	g.ReadSnapshot(func() {
		costs := g.OptionalCostsForCastLocked(controller, card)
		for i := range costs {
			if costs[i].ManaCost == "" {
				continue
			}
			limit := min(costs[i].MaxPayments(), optionalBestScan)
			best := -1
			for k := 0; k <= limit; k++ {
				trial := params
				trial.OptionalCosts = optionalCountsWith(costs, params.OptionalCosts, i, k)
				// #9664: a kicker {X} with a floor ("X can't be 0", Thieving
				// Skydiver) is priced at no less than that floor. The picker
				// asks before the X picker opens, at X = 0, where the kick
				// would cost nothing and the announce gate refuses it.
				trial.XValue = max(trial.XValue, OptionalCostsXFloor(costs, trial.OptionalCosts))
				if !g.castFundedByAutoTapLocked(controller, card, trial, excluded, phyrexian) {
					break
				}
				best = k
			}
			if best >= 0 {
				out[i] = best
			}
		}
	})
	return out
}

// optionalCountsWith is `announced` (the wire's repeated-index list)
// with index i paid exactly k times and without the other costs of i's
// exclusive group: the picker unticks them when i is ticked, so i is
// priced in their place.
func optionalCountsWith(costs []AdditionalCost, announced []int, i, k int) []int {
	group := costs[i].ExclusiveGroup
	out := make([]int, 0, len(announced)+k)
	for _, j := range announced {
		if j == i {
			continue
		}
		if group != "" && j >= 0 && j < len(costs) && costs[j].ExclusiveGroup == group {
			continue
		}
		out = append(out, j)
	}
	for range k {
		out = append(out, i)
	}
	return out
}

// castFundedByAutoTapLocked reports whether the auto-tapper can fund
// the cast `params` announces: the auto-tap preview's own question
// (lobby autoTapPreview), priced by the one pricer, the cost as this
// caster pays it, the announced Phyrexian life struck, and planned with
// the spell's source wish. Caller holds g.mu.
func (g *Game) castFundedByAutoTapLocked(controller uuid.UUID, card Card, params CastSpellParams, excluded map[uuid.UUID]bool, phyrexian int) bool {
	price, err := g.priceCastLocked(controller, card, params)
	if err != nil {
		return false
	}
	spend := ManaSpendForCastParams(price.Card, params).PaidBy(controller)
	cost := g.costAsPaidByExcludingLocked(controller, spend, price.Total, params.XValue, excluded)
	phyrexianLife := 0
	if phyrexian > 0 {
		if have := cost.PhyrexianSymbols(); phyrexian > have {
			phyrexian = have
		}
		if p := g.playerByIDLocked(controller); p != nil {
			cost, phyrexianLife = PhyrexianLifePlan(cost, p.ManaPool, spend, phyrexian)
		}
	}
	// #8676: the cast's own life, with this count of the optional cost,
	// comes off the plan's pain budget, as CastSpell's auto-tap plans it
	// (tap71, #8664).
	spend = spend.WithLifeOwed(g.castLifeOwedLocked(controller, card, params) + phyrexianLife)
	_, _, funded := g.autoTapTopUpLocked(controller, cost, params.XValue, spend, excluded, WantedManaSourcesFor(price.Card))
	return funded
}
