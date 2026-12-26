package heuristic

import (
	"sort"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// keep_mana_worth.go is #8513's Config.KeepHeldByWorth: of two held
// instants that cost the same, the keep reserves first the one worth
// more held.
//
// newManaKeep orders held instants cheapest first, so two of one cost
// fell back to hand order, and the first took the reserve the cast could
// spare. In judged95's seed 9510300 (round 12, esper-control) An Offer
// You Can't Refuse {U} came before Swords to Plowshares {W} with Avenger
// of Zendikar on an opponent's board: Elspeth, Sun's Champion kept the
// Island and spent all three white sources, so the Swords that holdUp
// had held the mana for could not be cast that turn cycle.
//
// The keep runs before the decision, so it cannot read holdUp's pick.
// It reads instead what holdCards would hold each card for: held
// removal at holdRemovalShare of its best cast at an opposing creature
// (heldRemovalPrice, the price holdUp's reason names), a counterspell at
// holdCounterShare of CounterValue less the card, at the chance an
// opponent casts into it. Anything else is worth 0 and keeps its place.
// Only the order of cards of one cost changes: two cheap answers are
// still kept over one expensive one.

// orderHeldByWorth reorders k.held, within each cost, by heldKeepWorth.
func (p *Policy) orderHeldByWorth(st *state, k *manaKeep) {
	if !p.cfg.KeepHeldByWorth || k == nil || len(k.held) < 2 || st.seat == nil {
		return
	}
	worth := make(map[string]float64, len(k.held))
	for _, h := range k.held {
		if c := st.handCard(h.id); c != nil && h.instant {
			worth[h.id] = p.heldKeepWorth(st, c)
		}
	}
	sort.SliceStable(k.held, func(i, j int) bool {
		a, b := k.held[i], k.held[j]
		if a.instant != b.instant {
			return a.instant
		}
		if at, bt := a.cost.total(), b.cost.total(); at != bt {
			return at < bt
		}
		return worth[a.id] > worth[b.id]
	})
}

// heldKeepWorth is what holding instant c through the opponents' turns
// is worth, as holdCards prices it, 0 when it is neither removal with a
// target nor a counterspell.
func (p *Policy) heldKeepWorth(st *state, c *protocol.CardView) float64 {
	if v, _, ok := p.heldRemovalPrice(st, c); ok {
		return holdRemovalShare * v
	}
	if c.TargetMode == "stack_spell" && isType(c, "instant") {
		return max(holdCounterShare*p.cfg.CounterValue-st.w.Hand, 0) * p.counterHoldChance(st)
	}
	return 0
}
