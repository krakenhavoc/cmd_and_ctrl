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
	if best == 0 {
		return []ParsedCost{first}
	}
	out := []ParsedCost{first}
	seen := map[string]bool{requirementsKey(first.Required): true}
	used := make([]bool, len(payers))
	paid := make([]bool, len(reqs))
	steps := 0
	var walk func(r, n int)
	walk = func(r, n int) {
		if len(out) >= tapRemainderCap || steps >= tapRemainderSteps {
			return
		}
		steps++
		// Not enough symbols left to reach the matching's count.
		if n+len(reqs)-r < best {
			return
		}
		if r == len(reqs) {
			if n != best {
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
	walk(0, 0)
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
	options := tapPermanentsRemainders(cost, tapCost, g.tapPermanentsPayersLocked(params.TapIDs), params.XValue)
	first := rest(options[0])
	if len(options) == 1 {
		return first
	}
	excluded := make(map[uuid.UUID]bool, len(params.TapIDs))
	for _, id := range params.TapIDs {
		excluded[id] = true
	}
	pays := func(c ParsedCost) bool {
		_, _, ok := g.autoTapTopUpMemoLocked(p.ID, c, 0, ManaSpendContext{}, excluded, 0, true, nil, true)
		return ok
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
