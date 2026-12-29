package game

import "github.com/google/uuid"

// autotap_pool_credit_held.go — tap86, #9323. ADR 0118 §1's top-up plans
// only what the floating pool leaves unpaid, and a hybrid cost can leave
// more than one shortfall (poolShortfalls): which hybrid pips the floating
// mana is credited to decides which pips the lands must pay. The planner
// took the first shortfall it could fund, whatever it left the held cards.
//
// Providence of Night {W/U}{U/B}{B/R}{R/G}{G/W} from {R}{U} floating, four
// Plains, three Mountains and a Swamp, beside a held {1}{B}: crediting the
// {U} to the {W/U} leaves the {U/B} for the Swamp, the only black source,
// and strands the held card. Crediting it to the {U/B} leaves {W/U}, {R/G}
// and {G/W} (or {B/R}) for Plains and a Mountain, and keeps the Swamp.
//
// For an auto-paid payment with held cards, the shortfalls that spend the
// whole pool are now weighed by what their first plan, climbed for the held
// cards (keepHeldCardsLocked), leaves the held cards (heldAboveKeep). The
// first shortfall moves back only for one that leaves strictly more.
//
// ORDERING ONLY: every shortfall is one the caller would have tried in
// turn, the plan still has to fund the cost, and the payment's pool
// allocation is unchanged (CR 601.2h: which mana pays which pip is the
// player's choice). Only shortfalls that spend all the floating mana are
// compared, so what floats after the payment is the same amount either
// way, and the judge, which reads the lands, sees the whole difference.
// The affordability probe skips it.

// maxHeldRankedShortfalls bounds how many shortfalls are planned and
// judged for one payment.
const maxHeldRankedShortfalls = 8

// heldRankedShortfallsLocked is `shorts` with the first moved behind a
// later one that spends the whole pool and whose plan leaves `p`'s held
// cards strictly better placed (see the file comment). `shorts` itself
// when nothing moves.
//
// Caller must hold g.mu.
func (g *Game) heldRankedShortfallsLocked(p *Player, shorts []ParsedCost, cost ParsedCost, xValue int, excluded map[uuid.UUID]bool, wish *autoTapWish, probe bool) []ParsedCost {
	if probe || len(shorts) < 2 {
		return shorts
	}
	held := wish.heldCards(g, p.ID)
	if len(held) == 0 {
		return shorts
	}
	pool := p.ManaPool.Total()
	size := func(c ParsedCost) int { return c.Generic + len(c.Required) }
	whole := cost.GenericWithX(xValue) + len(cost.Required)
	spendsPool := func(s ParsedCost) bool { return whole-size(s) == pool }
	sources := gatherWishedSources(g, p.ID, excluded, wish)
	best, bestAt := heldScore{}, -1
	for i, short := range shorts {
		if i >= maxHeldRankedShortfalls {
			break
		}
		plan, ok, _ := g.autoTapWishedDearLocked(p.ID, short, 0, excluded, wish)
		if !ok {
			continue
		}
		if bestAt < 0 && !spendsPool(short) {
			// The shortfall the caller funds first leaves floating mana
			// the judge would not see: keep the caller's order.
			return shorts
		}
		if !spendsPool(short) {
			continue
		}
		plan = g.keepHeldCardsLocked(p.ID, plan, short, excluded, wish)
		s := short
		j := &heldJudge{g: g, wish: wish, controller: p.ID, held: held, lands: wish.landDropColors(g, p.ID), base: excluded,
			sources: heldSourceMemo(g, wish), paid: &s}
		sc, _ := j.judge(plan, sources)
		if bestAt < 0 || sc.heldAboveKeep(best) {
			best, bestAt = sc, i
		}
	}
	if bestAt <= 0 {
		return shorts
	}
	out := make([]ParsedCost, 0, len(shorts))
	out = append(out, shorts[bestAt])
	for i, s := range shorts {
		if i != bestAt {
			out = append(out, s)
		}
	}
	return out
}
