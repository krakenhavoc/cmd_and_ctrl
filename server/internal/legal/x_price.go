package legal

import (
	"reflect"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// x_price.go — #9406: a cast whose price depends on the X it announces.
//
// Most prices don't: the modifiers settle once and only the {X} symbols
// grow, which solveCast searches. Reidane's {2} on a spell with mana value 4
// or greater, a "mana value 7 or greater" discount and Trinisphere all read
// the announced X (CR 202.3e, 601.2f), so there each X has its own price.
// game.CastPriceReadsXForEffect says which kind a cast is, and only that
// kind comes here for a search.

// pricedCast is a solved announcement with the price it was solved at.
type pricedCast struct {
	castSolve
	// printed is the price before any Phyrexian symbol is paid with life.
	printed game.ParsedCost
	// xMin is the smallest X payable at that same price: the lower end of
	// the X range the move may claim.
	xMin int
}

// solveCastAtPrice is solveCast at one settled price.
func (e *enumerator) solveCastAtPrice(
	priced game.ParsedCost,
	spend game.ManaSpendContext,
	floor, ceiling, reserved int,
	lifeAllowed bool,
	pool []uuid.UUID,
) (pricedCast, bool) {
	s, ok := e.solveCast(priced, spend, floor, ceiling, reserved, lifeAllowed, pool)
	return pricedCast{castSolve: s, printed: priced, xMin: floor}, ok
}

// solveCastPerX finds the largest X from floor to ceiling the seat can pay
// at that X's own price. The price is not monotonic in X (a discount can
// start at X = 7, a tax at X = 1), so it walks down from the top and stops
// at the first run of equal prices with a payable X. solveCast searches
// inside a run, so an unpayable run costs one search, not one per X.
func (e *enumerator) solveCastPerX(
	priceAt func(x int) (game.ParsedCost, error),
	spend game.ManaSpendContext,
	floor, ceiling, reserved int,
	lifeAllowed bool,
	pool []uuid.UUID,
) (pricedCast, bool) {
	floor = max(floor, 0)
	top := e.opts.MaxX
	if ceiling != noXCeiling {
		top = min(top, ceiling)
	}
	for top >= floor {
		priced, err := priceAt(top)
		lo := top
		for lo > floor {
			next, nextErr := priceAt(lo - 1)
			if (nextErr == nil) != (err == nil) || !reflect.DeepEqual(next, priced) {
				break
			}
			lo--
		}
		if err == nil {
			bound := top
			if top == e.opts.MaxX {
				// The caller's own ceiling, so the search still notes what
				// the MaxX cap cut (ADR 0122 §6.2).
				bound = ceiling
			}
			if s, ok := e.solveCastAtPrice(priced, spend, lo, bound, reserved, lifeAllowed, pool); ok {
				return s, true
			}
		}
		top = lo - 1
	}
	return pricedCast{}, false
}
