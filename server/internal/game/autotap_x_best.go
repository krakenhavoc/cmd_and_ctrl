package game

import "github.com/google/uuid"

// autotap_x_best.go — the largest X the auto-tapper can pay for (#7578).
//
// The X picker opens at a number and lets the player change it. Its
// opening number used to be the client's count of untapped mana
// permanents minus one, which knows nothing of the cost: it is one too
// many for Hydroid Krasis's {X}{G}{U}, two too many for Genesis Wave's
// {X}{G}{G}{G}, twice too many for Walking Ballista's {X}{X}, and too
// few beside Sol Ring or Gaea's Cradle. In tap25's audit it was wrong
// on most X casts, so a player who confirmed the opening number was
// refused, or cast for less than the mana allowed.
//
// The server can answer the question exactly with the planner the
// payment itself uses. AutoTapLargestX scans X upward from 0 and stops
// at the first X the plan cannot fund, under one read lock. It is a
// suggestion for the picker and nothing else: the player can still
// type any X, and the cast is priced and paid as before.

// autoTapLargestXScan bounds the scan. Past it the picker opens at the
// bound and the player types more, which no Commander board needs.
const autoTapLargestXScan = 64

// AutoTapLargestX is the largest X from 0 up to `ceiling` (a negative
// ceiling is none, then autoTapLargestXScan) at which
// AutoTapPlanToppingUp funds `cost`, and false when X = 0 cannot be
// funded or the cost has no {X}. `taps` is how many permanents the
// announcement taps to waterbend (#8888): each pays {1} of the generic at
// every X tried, so `cost` is the cost before them. 0 for anything else.
// Read-only.
//
// The scan stops at the first X that cannot be funded. Payability only
// rises with X across a mana-value gate (#4694, mana spendable only on
// a spell of mana value N or more), which this leaves out: the picker
// then opens low, never above what the mana can pay.
func (g *Game) AutoTapLargestX(
	controller uuid.UUID,
	cost ParsedCost,
	spend ManaSpendContext,
	excluded map[uuid.UUID]bool,
	prefer ManaSourceKinds,
	ceiling int,
	taps int,
) (best int, ok bool) {
	if cost.XSlots == 0 {
		return 0, false
	}
	g.ReadSnapshot(func() {
		best, ok = largestFundedX(ceiling, func(x int) bool {
			_, _, funded := g.autoTapTopUpLocked(controller, WaterbendReduced(cost, x, taps), x, spend, excluded, prefer)
			return funded
		})
	})
	return best, ok
}

// AutoTapLargestCastX is AutoTapLargestX for a cast whose price has
// already folded its {X} into the generic (#8888). Convoke, improvise and
// a waterbend cost settle X before they subtract the taps, and delve does
// before it subtracts the exiled cards, so the cost such a cast pays has
// no {X} left to scan and the picker was told nothing. How much of the
// taps and the cards still pays for something depends on X too, so this
// prices the cast `params` announces once per X, the way
// AutoTapLargestOptionalPayments prices it once per count. That costs a
// pricing per step, so a cost that kept its {X} goes through
// AutoTapLargestX.
//
// False when X = 0 cannot be funded, or when the cast pays no mana for X
// (a "pay X life" alone). `phyrexian` is the announced number of
// Phyrexian symbols paid with life. params.XValue is not read.
// Read-only.
func (g *Game) AutoTapLargestCastX(
	controller uuid.UUID,
	card Card,
	params CastSpellParams,
	excluded map[uuid.UUID]bool,
	phyrexian int,
	ceiling int,
) (best int, ok bool) {
	g.ReadSnapshot(func() {
		params.XValue = 0
		price, err := g.priceCastLocked(controller, card, params)
		if err != nil {
			return
		}
		// Base is the cost before the fold; a waterbend {X} is no part of
		// it and is asked of the tap cost itself.
		if price.Base.XSlots == 0 && !g.tapCostForCastParamsLocked(controller, price.Card, params).DemandsX() {
			return
		}
		best, ok = largestFundedX(ceiling, func(x int) bool {
			params.XValue = x
			return g.castFundedByAutoTapLocked(controller, card, params, excluded, phyrexian)
		})
	})
	return best, ok
}

// largestFundedX is the scan both share: X from 0 up to `ceiling` (a
// negative ceiling is none, then autoTapLargestXScan), stopping at the
// first X `funded` refuses.
func largestFundedX(ceiling int, funded func(x int) bool) (int, bool) {
	limit := autoTapLargestXScan
	if ceiling >= 0 && ceiling < limit {
		limit = ceiling
	}
	best := -1
	for x := 0; x <= limit && funded(x); x++ {
		best = x
	}
	if best < 0 {
		return 0, false
	}
	return best, true
}
