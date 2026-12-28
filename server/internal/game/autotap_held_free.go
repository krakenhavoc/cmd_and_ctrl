package game

import "github.com/google/uuid"

// autotap_held_free.go — tap65 (#8556): a costed plan that keeps a held
// card payable for free.
//
// tap48's painless count (heldScore.painless, #8184) ranks a plan that
// leaves the held cards payable without life above one that leaves them
// payable only with it, and heldScore.free (#8556) breaks a tie there by
// counting a held card left only to a Treasure as not free either. The ordinary planner's
// held-cards climb only weighs ordinary plans, so where the plan that
// keeps the held card free funds a filter land, it was never asked for:
// Forest, Sol Ring, Watery Grave and Twilight Mire paid {3}{B} with the
// Grave's {B}, Sol Ring and the Mire's {C}, which leaves a held {U} to a
// Treasure or to Mana Confluence. The Forest's {G} into the Mire pays the
// same with the same three taps and keeps the Grave for the {U}.
//
// When the ordinary plan spends nothing dear and leaves a held card that
// is payable but not for free, the costed planner is asked with every
// dear candidate left out (cheapSource, as #6779's retry is) and its plan
// weighed by betterCostedLocked. It is taken only when the held-cards
// judge ranks it higher, it spends nothing the ordinary plan did not
// (heldThrift.noDearerThan, taps included), it floats nothing
// (costedOvershoots) and the payment funds it on a clone (the caller's
// planFundsLocked). ORDERING ONLY.
//
// Caller must hold g.mu.
func (g *Game) freeHeldCostedLocked(p *Player, plan tapPlan, cost ParsedCost, xValue int, excluded map[uuid.UUID]bool, wish *autoTapWish) (tapPlan, bool) {
	held := wish.heldCardsRead(g, p.ID)
	if len(held) == 0 || g.producesManaReplacementsExistLocked() {
		return nil, false
	}
	costed := netPositiveCosted(gatherSources(g, p.ID, excluded, wish.withoutRestricted(), true))
	if len(costed) == 0 {
		return nil, false
	}
	all := append(append([]tapSource(nil), gatherWishedSources(g, p.ID, excluded, wish)...), costed...)
	j := &heldJudge{g: g, wish: wish, controller: p.ID, held: held, lands: wish.landDropColors(g, p.ID), base: excluded,
		sources: heldSourceMemo(g, wish)}
	before, beforeThrift := j.judge(plan, all)
	if before.free >= before.payable {
		return nil, false
	}
	cplan, ok := g.autoTapCostedKeepingLocked(p, cost, xValue, excluded, wish, cheapSource)
	if !ok {
		return nil, false
	}
	if better, bok := g.betterCostedLocked(p, cplan, cost, xValue, excluded, wish); bok {
		cplan = better
	}
	after, afterThrift := j.judge(cplan, all)
	if !after.better(before) || after.free <= before.free || !afterThrift.noDearerThan(beforeThrift) ||
		plannedPermanents(cplan) > plannedPermanents(plan) || costedOvershoots(cplan, all, cost, xValue) {
		return nil, false
	}
	return cplan, true
}
