package game

import "github.com/google/uuid"

// autotap_burn.go — tap70 (#8641): the mana a plan floats, under a
// mana-burn static.
//
// Yurlok of Scorch Thrash and a face-up Jace's Zendikar say "a player
// losing unspent mana causes that player to lose that much life"
// (ManaPoolLosesLife, manaBurnLocked). Everywhere else a plan that floats
// a mana costs nothing, and the planner lets Sol Ring overshoot a {1}
// rather than tap a Mind Stone it keeps back for its draw (#6690's Keep).
// Under burn that float is life as certain as a painland's, and the
// generic order already ranks a painland's life above a Keep source
// (cmpGenericAbove's pain, cmpGenericBelow's keep).
//
// So, when burn applies to the payer and the plan still overshoots after
// trimOvershootLocked, lessBurnLocked tries the plans one swap away (one
// unplanned candidate let in, one planned permanent left out, as
// swapInFitLocked builds them) and takes the one that floats least,
// provided it leaves the held cards as payable, alone and together, and
// spends nothing the plan does not (heldThrift: no Treasure, card, life,
// energy, frozen source or tap more). A Keep source may be tapped for it.
// Between plans that float as little, the held-cards judge decides.
//
// ORDERING ONLY: the same cost from the same candidates, a caller's locks
// and exclusions kept, the plan still checked by planFundsLocked.

// burnsUnspentManaLocked reports whether mana `controller` loses as a step
// ends costs them that much life, and is not kept instead (Upwelling).
//
// Caller must hold g.mu (a read lock is enough).
func (g *Game) burnsUnspentManaLocked(controller uuid.UUID) bool {
	p := g.playerByIDLocked(controller)
	if p == nil {
		return false
	}
	r := g.manaPoolRulesLocked(p, false)
	return r.burn && !r.keepAll
}

// planFloat is the mana `plan` makes beyond `short`.
func planFloat(plan tapPlan, sources []tapSource, short ParsedCost) int {
	made := 0
	for _, e := range plan {
		if s, ok := sourceFor(sources, e); ok {
			made += len(s.Slots)
		}
	}
	return max(0, made-short.Generic-len(short.Required))
}

// lessBurnPlanLocked is the step above for the plan a payment settled
// on: `plan` pays `short` of `cost` for `p`. Only a plan of plain sources
// (no Signet's costed row) is weighed, and the one taken must still fund
// the cost (planFundsLocked).
//
// Caller must hold g.mu.
func (g *Game) lessBurnPlanLocked(p *Player, plan tapPlan, short, cost ParsedCost, xValue int, ctx ManaSpendContext,
	excluded map[uuid.UUID]bool, wish *autoTapWish) tapPlan {
	if len(plan) == 0 || !g.burnsUnspentManaLocked(p.ID) {
		return plan
	}
	sources := gatherWishedSources(g, p.ID, excluded, wish)
	for _, e := range plan {
		if _, ok := sourceFor(sources, e); !ok {
			return plan
		}
	}
	if !overshoots(plan, sources, short) {
		return plan
	}
	j := &heldJudge{g: g, wish: wish, controller: p.ID, held: wish.heldCards(g, p.ID), lands: wish.landDropColors(g, p.ID), base: excluded,
		sources: heldSourceMemo(g, wish), paid: &short}
	if alt := g.lessBurnLocked(j, p.ID, short, excluded, wish, sources, plan); !samePlan(alt, plan) && g.planFundsLocked(p, alt, short, cost, xValue, ctx) {
		return alt
	}
	return plan
}

// lessBurnLocked is lessBurnPlanLocked's search. It tries at most heldSearchCap plans.
//
// Caller must hold g.mu.
func (g *Game) lessBurnLocked(j *heldJudge, controller uuid.UUID, short ParsedCost, excluded map[uuid.UUID]bool, wish *autoTapWish,
	sources []tapSource, best tapPlan) tapPlan {
	base, spent := j.judge(best, sources)
	baseFloat := planFloat(best, sources, short)
	var ins, outs []uuid.UUID
	seenIn, seenOut := map[string]bool{}, map[string]bool{}
	for _, s := range sources {
		if _, named := excluded[s.CardID]; named || best.hasCard(s.CardID) {
			continue
		}
		if name := g.sourceNameLocked(s.CardID); !seenIn[name] {
			seenIn[name] = true
			ins = append(ins, s.CardID)
		}
	}
	for _, e := range best {
		// A permanent the cast sacrifices (ADR 0135 §4) leaves anyway.
		if _, named := excluded[e.CardID]; named {
			continue
		}
		if name := g.sourceNameLocked(e.CardID); !seenOut[name] {
			seenOut[name] = true
			outs = append(outs, e.CardID)
		}
	}
	next, nextFloat := best, baseFloat
	var nextScore heldScore
	tries := 0
	for _, in := range ins {
		for _, out := range outs {
			if tries >= heldSearchCap {
				return next
			}
			tries++
			only := make(map[uuid.UUID]bool, len(excluded)+len(sources))
			for id, full := range excluded {
				only[id] = full
			}
			for _, s := range sources {
				if _, named := only[s.CardID]; !named && s.CardID != in && !best.hasCard(s.CardID) {
					only[s.CardID] = true
				}
			}
			only[out] = true
			alt, ok, _ := g.autoTapWishedDearLocked(controller, short, 0, only, wish)
			if !ok {
				continue
			}
			f := planFloat(alt, sources, short)
			if f >= baseFloat || f > nextFloat {
				continue
			}
			sc, th := j.judge(alt, sources)
			if !th.noDearerThan(spent) || sc.payable < base.payable || sc.together < base.together {
				continue
			}
			if f == nextFloat && !sc.better(nextScore) {
				continue
			}
			next, nextFloat, nextScore = alt, f, sc
		}
	}
	return next
}
