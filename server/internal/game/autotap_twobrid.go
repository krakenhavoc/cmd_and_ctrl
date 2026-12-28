package game

import (
	"strings"

	"github.com/google/uuid"
)

// autotap_twobrid.go — #7675: a two-mana hybrid ({2/R}, CR 107.4e) is
// paid with two plain mana before a dear source.
//
// The coloured pass tries every source of the pip's colour, a point of
// life and a Treasure included, before it pays the pip as two generic. So
// Flame Javelin {2/R}{2/R}{2/R} cracked a third Treasure beside an
// untapped Forest and Island. fewerDearPlainLocked asks only for a plan
// with no dear source at all, and here one is unavoidable.

// lessDearTwobridLocked looks for a plan of `short` that pays some of its
// two-mana hybrids as generic and spends less than `plan` does. Each
// choice of those pips is solved with two generic in its place, as it is
// and with one of the plan's dear permanents left out at a time, the last
// one booked first. Of the plans found it takes the one that spends the
// fewest dear sources, then the least life, then the least energy, then
// the one the held cards' judge ranks higher.
//
// ORDERING ONLY. Every dear permanent the result books, `plan` booked too;
// it keeps as many held cards payable, taps no more frozen sources, and
// gives up no source or rider the spell asks for. It may tap more
// permanents, the trade #6779 makes. The caller's locks and exclusions
// stay excluded, and the payer carries the plan out on a clone first
// (planFundsLocked). When no such plan exists the pips are paid as before.
//
// Caller must hold g.mu.
func (g *Game) lessDearTwobridLocked(controller uuid.UUID, plan tapPlan, short ParsedCost, excluded map[uuid.UUID]bool, wish *autoTapWish) (tapPlan, bool) {
	var pips []int
	for i, r := range short.Required {
		if r.isTwobrid() && !r.AnyMana {
			pips = append(pips, i)
		}
	}
	if len(pips) == 0 {
		return nil, false
	}
	sources := gatherWishedSources(g, controller, excluded, wish)
	dear := map[uuid.UUID]bool{}
	leave := []uuid.UUID{}
	for i := len(plan) - 1; i >= 0; i-- {
		if s, ok := sourceFor(sources, plan[i]); ok && dearSource(s) {
			dear[s.CardID] = true
			leave = append(leave, s.CardID)
		}
	}
	leave = append(leave, uuid.Nil) // and none left out
	j := &heldJudge{g: g, wish: wish, controller: controller, held: wish.heldCards(g, controller), lands: wish.landDropColors(g, controller), base: excluded, paid: &short,
		sources: heldSourceMemo(g, wish)}
	was, spent := j.judge(plan, sources)
	bound := spent
	bound.taps = len(sources)
	var best tapPlan
	var bestScore heldScore
	bestSpent := spent
	tries := 0
	for _, cost := range twobridsAsGeneric(short, pips) {
		for _, id := range leave {
			// A permanent the cast sacrifices (ADR 0135 §4) leaves anyway.
			if _, named := excluded[id]; named {
				continue
			}
			if tries >= heldSearchCap {
				return best, best != nil
			}
			tries++
			ex := make(map[uuid.UUID]bool, len(excluded)+1)
			for k, full := range excluded {
				ex[k] = full
			}
			ex[id] = true
			alt, ok, _ := g.autoTapWishedDearLocked(controller, cost, 0, ex, wish)
			if !ok || !dearWithin(alt, sources, dear) {
				continue
			}
			sc, th := j.judge(alt, sources)
			if sc.payable < was.payable || !th.noDearerThan(bound) {
				continue
			}
			if c := cmpDearSpent(th, bestSpent); c < 0 || (c == 0 && best != nil && sc.better(bestScore)) {
				best, bestScore, bestSpent = alt, sc, th
			}
		}
	}
	return best, best != nil
}

// twobridsAsGeneric is `cost` with one or more of its two-mana hybrids
// (`pips`, positions in Required) paid as generic, each distinct cost
// once.
func twobridsAsGeneric(cost ParsedCost, pips []int) []ParsedCost {
	pips = pips[:min(len(pips), 5)]
	var out []ParsedCost
	seen := map[string]bool{}
	for mask := 1; mask < 1<<len(pips); mask++ {
		c := cost
		c.Required = nil
		struck := map[int]bool{}
		for k, i := range pips {
			if mask&(1<<k) != 0 {
				struck[i] = true
				c.Generic += cost.Required[i].NumericAlt
			}
		}
		var key []string
		for i, r := range cost.Required {
			if !struck[i] {
				c.Required = append(c.Required, r)
				key = append(key, requirementKey(r))
			}
		}
		if k := strings.Join(key, ""); !seen[k] {
			seen[k] = true
			out = append(out, c)
		}
	}
	return out
}

// dearWithin reports whether every dear source `plan` books belongs to a
// permanent in `dear`.
func dearWithin(plan tapPlan, sources []tapSource, dear map[uuid.UUID]bool) bool {
	for _, e := range plan {
		if s, ok := sourceFor(sources, e); ok && dearSource(s) && !dear[s.CardID] {
			return false
		}
	}
	return true
}

// cmpDearSpent orders two plans by the dear sources they spend, then the
// life, then the energy: negative when `a` spends less.
func cmpDearSpent(a, b heldThrift) int {
	for _, d := range []int{a.dear - b.dear, a.pain - b.pain, a.energy - b.energy} {
		if d != 0 {
			return d
		}
	}
	return 0
}
