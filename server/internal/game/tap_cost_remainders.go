package game

import (
	"math/bits"
	"slices"
	"strings"

	"github.com/google/uuid"
)

// tap_cost_remainders.go — tap42 (#8099): which coloured symbols the
// creatures tapped for convoke pay.
//
// CR 702.51a: "each creature you tap while casting this spell pays for
// {1} or one mana of that creature's color". The player chooses the
// symbol. tapPermanentsAdjusted settles it with a maximum matching that
// gives each creature the first symbol it covers in the order the cost
// is written, without looking at the caster's mana. A green-white
// creature convoking Guardian of Vitu-Ghazi ({6}{G}{W}) beside seven
// Forests was put on the {G}, which left {6}{W} and refused the cast,
// where the creature on the {W} leaves {6}{G} the Forests pay.
//
// So when the named creatures can pay more than one set of coloured
// symbols with as many of them, the cast is priced at the first set,
// in the matching's order, whose remainder the caster's mana pays. The
// matching's own set comes first, so a cast that paid before is priced
// as before, and with none payable the price is the matching's.
// Weaker never stronger: every set is one the rules allow, and the
// payment is still made by the ordinary planner against that remainder.

// The same choice covers a two-mana hybrid (#9404). CR 601.2b has the
// player announce which half of a {2/B} they pay, so a payment that pays
// generic mana only may pay {1} of its {2}: a colourless creature, an
// improvising artifact (CR 702.126a), a delved card (CR 702.66a). The
// generic mana in the cost is paid first, and no more hybrids are
// announced as {2} than the payment needs, so the lands may still pay
// the rest either way.

// tapRemainderCap bounds the search over assignments: at most this many
// distinct remainders, from at most tapRemainderSteps assignment steps.
const (
	tapRemainderCap   = 16
	tapRemainderSteps = 4096
)

// genericPayable is how much of `cost` at the announced X a payment for
// generic mana may pay: the generic mana, and the {2} of each {2/B}. An
// X that only some colours may pay is not generic (#2556).
func genericPayable(cost ParsedCost, x int) int {
	n := cost.Generic
	if cost.SpendOnly == nil || !cost.SpendOnly.XOnly {
		n = cost.GenericWithX(x)
	}
	for _, r := range cost.Required {
		if r.isTwobrid() {
			n = satAddMana(n, r.NumericAlt)
		}
	}
	return max(n, 0)
}

// settledForPayment is the cost with its X written out for a payment
// that comes off it: "Spend only black mana on X" as the coloured
// symbols it means, so the restriction survives (#2556, #9407), and any
// other X as generic mana.
func (c ParsedCost) settledForPayment(x int) ParsedCost {
	if c.SpendOnly != nil && c.SpendOnly.XOnly {
		// Written out one requirement at a time (#3909): the cost is read
		// by every reader of a priced cast cost, not only by the payment.
		c = c.foldSpendOnly(x).unfolded()
	}
	out := c.SettleX(x)
	out.Required = append([]ColorRequirement(nil), c.Required...)
	return out
}

// twobridSplits calls yield with `cost` under each announcement of its
// two-mana hybrids, fewest announced as {2} first. When yield accepts
// one, every announcement of more hybrids that includes it is skipped:
// the extra {2} pays nothing the hybrid itself would not. yield's second
// answer stops the walk.
func twobridSplits(cost ParsedCost, yield func(ParsedCost) (accepted, stop bool)) {
	var hybrids []int
	for i, r := range cost.Required {
		// No printed cost has more than five.
		if r.isTwobrid() && len(hybrids) < 10 {
			hybrids = append(hybrids, i)
		}
	}
	var accepted []uint
	seen := map[string]bool{}
	for size := 0; size <= len(hybrids); size++ {
	next:
		for set := uint(0); set < 1<<len(hybrids); set++ {
			if bits.OnesCount(set) != size {
				continue
			}
			for _, a := range accepted {
				if set&a == a {
					continue next
				}
			}
			split := cost
			if size > 0 {
				split.Required = make([]ColorRequirement, 0, len(cost.Required))
				h := 0
				for i, r := range cost.Required {
					if h < len(hybrids) && hybrids[h] == i {
						h++
						if set&(1<<(h-1)) != 0 {
							split.Generic += r.NumericAlt
							continue
						}
					}
					split.Required = append(split.Required, r)
				}
				key := requirementsKey(split.Required)
				if seen[key] {
					continue
				}
				seen[key] = true
			}
			ok, stop := yield(split)
			if stop {
				return
			}
			if ok {
				accepted = append(accepted, set)
			}
		}
	}
}

// tapPermanentsRemainders is every distinct cost the tapped permanents
// `payers` can leave of `cost` while paying as many coloured symbols as
// the matching does, the matching's own first. A waterbend, a chain, or
// nothing to choose between yields tapPermanentsAdjusted's one answer.
func tapPermanentsRemainders(cost ParsedCost, c *TapPermanentsCost, payers []Card, xValue int) []ParsedCost {
	if c.Empty() || c.Extra != "" || len(payers) == 0 {
		return []ParsedCost{tapPermanentsAdjusted(cost, c, payers, xValue)}
	}
	return tapRemainders(cost.settledForPayment(xValue), c.ColorClause, payers, tapRemainderCap)
}

// tapRemainders is up to `limit` of those costs, of a cost whose X is
// settled. `colors` is convoke's colour clause; without it every payer
// pays generic mana. When the payers are more than the cost can take the
// extra ones pay nothing; CastSpell refuses that (tapsAllPay).
func tapRemainders(cost ParsedCost, colors bool, payers []Card, limit int) []ParsedCost {
	coloured := payers
	if !colors {
		coloured = nil
	}
	var out []ParsedCost
	twobridSplits(cost, func(split ParsedCost) (bool, bool) {
		if len(payers) > max(split.Generic, 0)+matchedCount(split.Required, coloured) {
			return false, false
		}
		out = append(out, matchedRemainders(split, coloured, len(payers), limit-len(out))...)
		return true, len(out) >= limit
	})
	if len(out) == 0 {
		out = matchedRemainders(cost, coloured, len(payers), limit)
	}
	return out
}

// matchedCount is how many of `reqs` the payers can pay by colour.
func matchedCount(reqs []ColorRequirement, payers []Card) int {
	n := 0
	if len(payers) == 0 {
		return 0
	}
	for _, a := range matchPayersToRequirements(reqs, payers) {
		if a >= 0 {
			n++
		}
	}
	return n
}

// matchedRemainders is up to `limit` distinct costs that `n` payers leave
// of `cost` when as many as can pay a coloured symbol do, and the others
// pay generic mana.
func matchedRemainders(cost ParsedCost, payers []Card, n, limit int) []ParsedCost {
	reqs := cost.Required
	first := cost
	first.Required = make([]ColorRequirement, 0, len(reqs))
	// The matching's count: how many coloured symbols the creatures pay.
	best := 0
	for i, a := range matchPayersToRequirements(reqs, payers) {
		if a >= 0 {
			best++
			continue
		}
		first.Required = append(first.Required, reqs[i])
	}
	first.Generic -= max(min(n-best, first.Generic), 0)
	out := []ParsedCost{first}
	if best == 0 || limit <= 1 || len(reqs) < 2 {
		return out
	}
	seen := map[string]bool{requirementsKey(first.Required): true}
	return remaindersPaying(cost, payers, n, best, limit, seen, out)
}

// remaindersPaying appends to `out`, up to `limit` in all, the distinct
// costs `n` payers leave of `cost` when exactly `target` of them pay a
// coloured symbol and the others pay generic mana, in the matching's
// order. `seen` holds the remainders already listed.
func remaindersPaying(cost ParsedCost, payers []Card, n, target, limit int, seen map[string]bool, out []ParsedCost) []ParsedCost {
	reqs := cost.Required
	used := make([]bool, len(payers))
	paid := make([]bool, len(reqs))
	steps := 0
	var walk func(r, k int)
	walk = func(r, k int) {
		if len(out) >= limit || steps >= tapRemainderSteps {
			return
		}
		steps++
		// Not enough symbols left to reach the count sought, or past it.
		if k+len(reqs)-r < target || k > target {
			return
		}
		if r == len(reqs) {
			if k != target {
				return
			}
			kept := make([]ColorRequirement, 0, len(reqs)-k)
			for i, req := range reqs {
				if !paid[i] {
					kept = append(kept, req)
				}
			}
			if key := requirementsKey(kept); !seen[key] {
				seen[key] = true
				alt := cost
				alt.Required = kept
				alt.Generic -= max(min(n-k, alt.Generic), 0)
				out = append(out, alt)
			}
			return
		}
		for p := range payers {
			if used[p] || !payerCoversRequirement(payers[p], reqs[r]) {
				continue
			}
			used[p], paid[r] = true, true
			walk(r+1, k+1)
			used[p], paid[r] = false, false
		}
		walk(r+1, k)
	}
	walk(0, 0)
	return out
}

// fewerColouredRemainders is tap124's answer to #9534: up to `limit`
// distinct costs the convoking `payers` leave of `cost` (its X settled)
// when they pay fewer coloured symbols than the matching does, most
// coloured first. CR 702.51a lets each creature pay for {1} instead of
// a mana of its colour, so every creature off a coloured symbol takes
// one generic; a count that would leave a creature nothing to pay is
// not offered.
func fewerColouredRemainders(cost ParsedCost, payers []Card, limit int) []ParsedCost {
	n := len(payers)
	best := matchedCount(cost.Required, payers)
	var out []ParsedCost
	seen := map[string]bool{}
	for target := best - 1; target >= 0 && len(out) < limit; target-- {
		if n-target > max(cost.Generic, 0) {
			break
		}
		out = remaindersPaying(cost, payers, n, target, limit, seen, out)
	}
	return out
}

// tapsAllPay reports whether every one of `payers` pays for something in
// `cost` under the one tap cost `c` (#9407). CR 702.51a: a creature
// tapped for convoke pays "for one generic mana" or one mana of its own
// colour, so a white creature has nothing to pay once only {R} is left.
func tapsAllPay(c *TapPermanentsCost, cost ParsedCost, payers []Card, x int) bool {
	if len(payers) == 0 {
		return true
	}
	if c.Empty() {
		return false
	}
	if c.Extra != "" {
		extra, err := ParseCost(c.Extra)
		if err != nil {
			return false
		}
		owed := extra.Generic + extra.XSlots*x
		if c.InCost {
			owed = min(owed, cost.GenericWithX(x))
		}
		return len(payers) <= owed
	}
	n := genericPayable(cost, x)
	if len(payers) <= n || !c.ColorClause {
		return len(payers) <= n
	}
	var reqs []ColorRequirement
	for _, r := range cost.settledForPayment(x).Required {
		if !r.isTwobrid() {
			reqs = append(reqs, r)
		}
	}
	return len(payers) <= n+matchedCount(reqs, payers)
}

// requirementsKey is a multiset key of coloured symbols, so two
// assignments that leave the same symbols owed are one remainder.
func requirementsKey(reqs []ColorRequirement) string {
	keys := make([]string, len(reqs))
	for i, r := range reqs {
		opts := slices.Clone(r.Options)
		slices.Sort(opts)
		keys[i] = strings.Join(opts, "/")
		if r.Phyrexian {
			keys[i] += "!p"
		}
		if r.HasNumericAlt {
			keys[i] += "!n"
		}
		if r.Snow || r.Legendary || r.Rainbow {
			keys[i] += "!s"
		}
	}
	slices.Sort(keys)
	return strings.Join(keys, ",")
}

// costAfterTapsChoosingLocked is costAfterTapsLocked with the choice
// above: `rest` applies what follows the taps (delve, loyalty) and gives
// every cost that can leave, and the first one the caster's mana pays is
// the price.
//
// Caller must hold g.mu.
func (g *Game) costAfterTapsChoosingLocked(cost ParsedCost, p *Player, card Card, params CastSpellParams, rest func(ParsedCost) []ParsedCost) ParsedCost {
	var tapCost *TapPermanentsCost
	if p != nil && len(params.TapIDs) > 0 {
		tapCost = g.tapCostForCastParamsLocked(p.ID, card, params)
	}
	var options []ParsedCost
	if tapCost.Empty() || tapCost.HasChain() {
		options = rest(g.costAfterTapsLocked(cost, p, card, params))
		return g.firstPayableLocked(p, options, params.TapIDs)
	}
	payers := g.tapPermanentsPayersLocked(params.TapIDs)
	for _, c := range tapPermanentsRemainders(cost, tapCost, payers, params.XValue) {
		options = append(options, rest(c)...)
	}
	chosen := g.firstPayableLocked(p, options, params.TapIDs)
	if claim := params.PhyrexianLife; claim > 0 && p != nil && g.lifePayableSymbolsLocked(p, chosen) < claim &&
		tapCost.ColorClause && tapCost.Extra == "" {
		for _, c := range fewerColouredRemainders(cost.settledForPayment(params.XValue), payers, tapRemainderCap) {
			options = append(options, rest(c)...)
		}
		if alt, ok := g.keepingLifeClaimLocked(p, options, params.TapIDs, claim); ok {
			return alt
		}
	}
	return chosen
}

// lifePayableSymbolsLocked is how many of `cost`'s symbols a life claim
// may strike: its Phyrexian symbols, and its {B} under a life-for-mana
// grant (ADR 0131), counted as strikePhyrexianLifeLocked counts them.
// Caller must hold g.mu.
func (g *Game) lifePayableSymbolsLocked(p *Player, cost ParsedCost) int {
	return g.grantLifeForManaLocked(p.ID, cost).PhyrexianSymbols()
}

// keepingLifeClaimLocked is the price of a convoke cast that announced
// a life claim (CR 601.2b) the chosen remainder can't hold, because the
// creatures were put on the very symbols the claim names (#9534):
// K'rrik, Son of Yawgmoth and one other black creature convoking Lethal
// Scheme ({2}{B}{B}) with a claim of 2 were matched to {B}{B}, which
// left {2} and nothing for the claim to strike. Of `options`, the
// matching's remainders and then those where the creatures pay fewer
// coloured symbols, it is the first that leaves as many life-payable
// symbols as the claim and whose rest, with the claim struck, `p`'s
// mana pays; failing a payable one, the first that leaves enough
// symbols. ok is false when none does, and the cast is priced as
// before, so the strike refuses the claim as it always has.
//
// Weaker never stronger: every remainder is an assignment the rules
// allow, and the life is still paid by the one strike-and-pay helper.
//
// Caller must hold g.mu.
func (g *Game) keepingLifeClaimLocked(p *Player, options []ParsedCost, tapped []uuid.UUID, claim int) (ParsedCost, bool) {
	excluded := make(map[uuid.UUID]bool, len(tapped))
	for _, id := range tapped {
		excluded[id] = true
	}
	var fallback ParsedCost
	found := false
	for _, c := range options {
		granted := g.grantLifeForManaLocked(p.ID, c)
		if granted.PhyrexianSymbols() < claim {
			continue
		}
		struck, _ := PhyrexianLifePlan(granted, p.ManaPool, ManaSpendContext{}, claim)
		if _, _, ok := g.autoTapTopUpMemoLocked(p.ID, struck, 0, ManaSpendContext{}, excluded, 0, true, nil, true); ok {
			return c, true
		}
		if !found {
			fallback, found = c, true
		}
	}
	return fallback, found
}

// firstPayableLocked is the first of `options` that `p`'s mana pays with
// the permanents in `tapped` kept out of it, or the first of all when
// none is payable. Caller must hold g.mu.
func (g *Game) firstPayableLocked(p *Player, options []ParsedCost, tapped []uuid.UUID) ParsedCost {
	if len(options) == 1 || p == nil {
		return options[0]
	}
	excluded := make(map[uuid.UUID]bool, len(tapped))
	for _, id := range tapped {
		excluded[id] = true
	}
	for _, c := range options {
		if _, _, ok := g.autoTapTopUpMemoLocked(p.ID, c, 0, ManaSpendContext{}, excluded, 0, true, nil, true); ok {
			return c
		}
	}
	return options[0]
}
