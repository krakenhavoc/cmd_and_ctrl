package game

import (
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

// tapRemainderCap bounds the search over assignments: at most this many
// distinct remainders, from at most tapRemainderSteps assignment steps.
const (
	tapRemainderCap   = 16
	tapRemainderSteps = 4096
)

// tapPermanentsRemainders is every distinct cost the convoke creatures
// `payers` can leave of `cost` while paying as many coloured symbols as
// the matching does, the matching's own first. A cost with no colour
// clause, a chain, or nothing for a creature to choose between yields
// tapPermanentsAdjusted's one answer.
func tapPermanentsRemainders(cost ParsedCost, c *TapPermanentsCost, payers []Card, xValue int) []ParsedCost {
	return tapPermanentsRemaindersPaying(cost, c, payers, xValue, -1)
}

// tapPermanentsRemaindersPaying is tapPermanentsRemainders with the
// creatures paying as few as `fewest` coloured symbols (tap88, #9534):
// each creature not on a coloured symbol pays {1} instead (CR
// 702.51a), so a remainder that pays n of them takes len(payers)-n off
// the generic. Only remainders where every creature pays something
// are kept: the settled generic must cover those left over. A
// negative `fewest` is the matching's count, tapPermanentsRemainders'
// answer. Remainders come most coloured first, in the matching's
// order within a count.
func tapPermanentsRemaindersPaying(cost ParsedCost, c *TapPermanentsCost, payers []Card, xValue, fewest int) []ParsedCost {
	first := tapPermanentsAdjusted(cost, c, payers, xValue)
	if c.Empty() || c.Extra != "" || !c.ColorClause || len(payers) < 1 || len(cost.Required) < 2 {
		return []ParsedCost{first}
	}
	reqs := cost.Required
	// The matching's count: how many coloured symbols the creatures pay.
	best := 0
	for _, a := range matchPayersToRequirements(reqs, payers) {
		if a >= 0 {
			best++
		}
	}
	if fewest < 0 || fewest > best {
		fewest = best
	}
	if best == 0 {
		return []ParsedCost{first}
	}
	settled := cost.SettleX(xValue)
	out := []ParsedCost{first}
	seen := map[string]bool{requirementsKey(first.Required): true}
	used := make([]bool, len(payers))
	paid := make([]bool, len(reqs))
	steps := 0
	target := best
	var walk func(r, n int)
	walk = func(r, n int) {
		if len(out) >= tapRemainderCap || steps >= tapRemainderSteps {
			return
		}
		steps++
		// Not enough symbols left to reach the count sought.
		if n+len(reqs)-r < target || n > target {
			return
		}
		if r == len(reqs) {
			if n != target {
				return
			}
			kept := make([]ColorRequirement, 0, len(reqs)-n)
			for i, req := range reqs {
				if !paid[i] {
					kept = append(kept, req)
				}
			}
			if key := requirementsKey(kept); !seen[key] {
				seen[key] = true
				alt := first
				alt.Required = kept
				// Fewer coloured symbols than the matching: the rest
				// of the creatures pay generic.
				if n < best {
					alt.Generic = settled.Generic - (len(payers) - n)
				}
				out = append(out, alt)
			}
			return
		}
		for p := range payers {
			if used[p] || !payerCoversRequirement(payers[p], reqs[r]) {
				continue
			}
			used[p], paid[r] = true, true
			walk(r+1, n+1)
			used[p], paid[r] = false, false
		}
		walk(r+1, n)
	}
	for target = best; target >= fewest; target-- {
		// Every creature off a coloured symbol pays a generic one.
		if target < best && len(payers)-target > settled.Generic {
			break
		}
		steps = 0
		walk(0, 0)
	}
	return out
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
// above: `rest` applies what follows the taps (delve, loyalty), and the
// first remainder whose rest the caster's mana pays is the price.
//
// Caller must hold g.mu.
func (g *Game) costAfterTapsChoosingLocked(cost ParsedCost, p *Player, card Card, params CastSpellParams, rest func(ParsedCost) ParsedCost) ParsedCost {
	if p == nil || len(params.TapIDs) == 0 {
		return rest(g.costAfterTapsLocked(cost, p, card, params))
	}
	tapCost := g.tapCostForCastParamsLocked(p.ID, card, params)
	if tapCost.Empty() || tapCost.HasChain() {
		return rest(g.costAfterTapsLocked(cost, p, card, params))
	}
	payers := g.tapPermanentsPayersLocked(params.TapIDs)
	options := tapPermanentsRemainders(cost, tapCost, payers, params.XValue)
	first := rest(options[0])
	excluded := make(map[uuid.UUID]bool, len(params.TapIDs))
	for _, id := range params.TapIDs {
		excluded[id] = true
	}
	pays := func(c ParsedCost) bool {
		_, _, ok := g.autoTapTopUpMemoLocked(p.ID, c, 0, ManaSpendContext{}, excluded, 0, true, nil, true)
		return ok
	}
	if claim := params.PhyrexianLife; claim > 0 && g.lifePayableSymbolsLocked(p, first) < claim {
		if alt, ok := g.costAfterTapsKeepingLifeLocked(cost, tapCost, payers, p, params, rest, pays); ok {
			return alt
		}
	}
	if len(options) == 1 {
		return first
	}
	if pays(first) {
		return first
	}
	for _, o := range options[1:] {
		if alt := rest(o); pays(alt) {
			return alt
		}
	}
	return first
}

// lifePayableSymbolsLocked is how many of `cost`'s symbols a life claim
// may strike: its Phyrexian symbols, and its {B} under a life-for-mana
// grant (ADR 0131), counted as strikePhyrexianLifeLocked counts them.
// Caller must hold g.mu.
func (g *Game) lifePayableSymbolsLocked(p *Player, cost ParsedCost) int {
	return g.grantLifeForManaLocked(p.ID, cost).PhyrexianSymbols()
}

// costAfterTapsKeepingLifeLocked is tap88's answer to #9534: a cast
// that announced a life claim (CR 601.2b) the convoke matching's
// remainder can't hold, because the creatures were put on the very
// symbols the claim names. K'rrik, Son of Yawgmoth and one other black
// creature convoking Lethal Scheme ({2}{B}{B}) with a claim of 2 were
// matched to {B}{B}, which left {2} and nothing for the claim to
// strike. CR 702.51a lets each creature pay {1} instead, so the
// remainders where the creatures pay fewer coloured symbols are tried,
// most coloured first, and the first that leaves as many life-payable
// symbols as the claim and whose rest, with the claim struck, the
// caster's mana pays is the price; failing a payable one, the first
// that leaves enough symbols. ok is false when none does, and the
// caller prices the cast as before, so the strike refuses the claim as
// it always has.
//
// Weaker never stronger: every remainder is an assignment the rules
// allow, and the life is still paid by the one strike-and-pay helper.
//
// Caller must hold g.mu.
func (g *Game) costAfterTapsKeepingLifeLocked(cost ParsedCost, tapCost *TapPermanentsCost, payers []Card, p *Player, params CastSpellParams, rest func(ParsedCost) ParsedCost, pays func(ParsedCost) bool) (ParsedCost, bool) {
	claim := params.PhyrexianLife
	var fallback ParsedCost
	found := false
	for _, o := range tapPermanentsRemaindersPaying(cost, tapCost, payers, params.XValue, 0) {
		alt := rest(o)
		granted := g.grantLifeForManaLocked(p.ID, alt)
		if granted.PhyrexianSymbols() < claim {
			continue
		}
		struck, _ := PhyrexianLifePlan(granted, p.ManaPool, ManaSpendContext{}, claim)
		if pays(struck) {
			return alt, true
		}
		if !found {
			fallback, found = alt, true
		}
	}
	return fallback, found
}
