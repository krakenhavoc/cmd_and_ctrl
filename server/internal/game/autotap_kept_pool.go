package game

import "github.com/google/uuid"

// autotap_kept_pool.go — own-pool (#9932, owner decision of 2026-12-30;
// ADR 0118 §1's kept-mana amendment). ADR 0118 §1 has the auto-tapper
// plan only what the floating pool is missing, so pool mana is spent
// first. For mana that empties as the step ends that is right. For mana
// a static keeps past it (Leyline Tyrant's red, Omnath's green, a "you
// don't lose unspent mana" grant, a mark that lasts until end of turn)
// it spent a mana the player is banking and left a land untapped: with
// Leyline Tyrant, two untapped Forests and {R} floating, {1}{G} spent
// the {R} on the {1} and tapped one Forest.
//
// The auto-tapper now plans first against the pool with its kept mana
// left out, so untapped sources pay before the kept mana does. That plan
// is taken only when the clone check says it funds the cost (it does
// whenever the smaller pool's plan does, since the kept mana is still
// there); otherwise the ordinary top-up of the whole pool plans, so the
// kept mana still pays whatever the sources can't. The payment that
// follows spends the mana that empties first (#9877, #9931), which is
// the plan's own mana, and the kept mana stays.
//
// ORDERING ONLY: a probe (the enumerator's "can this be paid?") still
// asks of the whole pool, so which costs can be paid doesn't change.
// Manual payment, and a cast without auto-tap, spend the pool as before.

// keptPoolLastLocked is the plan that pays `cost` from `p`'s untapped
// sources and the part of the pool that empties as this step ends, or
// false when the pool keeps nothing, or keeps nothing that pool alone
// would not spend, or no such plan funds the cost.
//
// Caller must hold g.mu. Read-only: `p` is not changed.
func (g *Game) keptPoolLastLocked(
	p *Player,
	cost ParsedCost,
	xValue int,
	ctx ManaSpendContext,
	excluded map[uuid.UUID]bool,
	wish *autoTapWish,
) (tapPlan, ParsedCost, bool) {
	if len(p.ManaPool) == 0 {
		return nil, ParsedCost{}, false
	}
	kept := g.stepEndKeepLocked(p)
	var empties ManaPool
	for _, tok := range p.ManaPool {
		if !kept.lasts(tok) {
			empties = append(empties, tok)
		}
	}
	if len(empties) == len(p.ManaPool) {
		return nil, ParsedCost{}, false
	}
	// A shallow copy with the smaller pool: the planners read the pool
	// from the player they are given, and everything else from the game.
	// The live player is never written, so this is safe under a read lock.
	view := *p
	view.ManaPool = empties
	plan, short, ok := g.autoTapTopUpPoolLocked(&view, cost, xValue, ctx, excluded, wish, false)
	if !ok || len(plan) == 0 && !empties.CanPayFor(cost, xValue, ctx) {
		return nil, ParsedCost{}, false
	}
	// The clone check runs against the live player, whose pool still
	// holds the kept mana the payment may spend last.
	if !g.planFundsLocked(p, plan, short, cost, xValue, ctx) {
		return nil, ParsedCost{}, false
	}
	// tap129: the owner's rule taps lands, not a Treasure. A plan that
	// books a sacrifice, a card from hand, energy or a once-a-turn
	// ability is taken only when the whole pool's plan books as many.
	if n := g.keptPoolDearLocked(p.ID, plan, excluded, wish); n > 0 {
		full, _, ok := g.autoTapTopUpPoolLocked(p, cost, xValue, ctx, excluded, wish, false)
		if ok && g.keptPoolDearLocked(p.ID, full, excluded, wish) < n {
			return nil, ParsedCost{}, false
		}
	}
	return plan, short, true
}

// keptPoolDearLocked counts the entries of `plan` that spend more than a
// tap and life (dearSource without Pain): what keptPoolLastLocked won't
// spend to spare kept mana. A painland's colour is a land's tap, which
// the owner's rule takes. Caller must hold g.mu.
func (g *Game) keptPoolDearLocked(controller uuid.UUID, plan tapPlan, excluded map[uuid.UUID]bool, wish *autoTapWish) int {
	if len(plan) == 0 {
		return 0
	}
	sources := gatherWishedSources(g, controller, excluded, wish)
	n := 0
	for _, e := range plan {
		s, ok := sourceFor(sources, e)
		if ok && (s.lastResort() || s.LeavesHand || s.FreeOncePerTurn || s.Energy > 0 || s.Table) {
			n++
		}
	}
	return n
}

// poolHoldsKeptLocked reports whether `p`'s pool holds mana that stays
// past this step's end, so a payer's "the pool already pays" shortcut
// still asks for a plan that spares it. Caller must hold g.mu.
func (g *Game) poolHoldsKeptLocked(p *Player) bool {
	if len(p.ManaPool) == 0 {
		return false
	}
	kept := g.stepEndKeepLocked(p)
	for _, tok := range p.ManaPool {
		if kept.lasts(tok) {
			return true
		}
	}
	return false
}
