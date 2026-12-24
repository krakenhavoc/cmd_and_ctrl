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
// funded or the cost has no {X}. Read-only.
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
) (int, bool) {
	if cost.XSlots == 0 {
		return 0, false
	}
	limit := autoTapLargestXScan
	if ceiling >= 0 && ceiling < limit {
		limit = ceiling
	}
	best, ok := -1, false
	g.ReadSnapshot(func() {
		for x := 0; x <= limit; x++ {
			if _, _, funded := g.autoTapTopUpLocked(controller, cost, x, spend, excluded, prefer); !funded {
				break
			}
			best, ok = x, true
		}
	})
	return best, ok
}
