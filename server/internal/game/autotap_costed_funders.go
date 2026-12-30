package game

import "github.com/google/uuid"

// autotap_costed_funders.go — tap81, #9110: restricted mana may fund a
// costed source when its restriction admits that source's activation.
//
// A Powerstone's {C} "can't be spent to cast a nonartifact spell", and a
// Signet's "{1}, {T}" is an activated ability, which the restriction does
// not reach (CR 106.6 limits only the cast). So a Powerstone funds a
// Dimir Signet and the {U}{B} pays a creature. The costed planner gathers
// with no restricted output at all (#3874), because the solver could book
// a source's mana to the cost being paid as well as to a Signet's {1},
// and restricted mana may not pay a nonartifact cast. So the Powerstone
// and the Signet paid nothing.
//
// A funder is a restricted candidate the solver may book only to a chain
// member's cost (costedSrc.fundsOnly), and only to a chain whose every
// member's activation its restriction admits. It never pays the cost
// being paid, so nothing it books is mana the payment could not spend.
// The executor re-finds its ability under the activation it funds
// (plannedTap.FundsFor, plannedAbilityLocked), and the funding walk
// spends a restricted token that activation admits
// (payPlannedManaCostLocked).
//
// The funders are a last try: the costed search runs without them first,
// and with them only when that finds no plan. So every plan the planner
// made before is made exactly as before. Weaker than it could be, never
// stronger: a funder whose mana could also pay the cost (a Powerstone for
// an artifact spell) still only funds.

// costedFunder is one restricted candidate and the costed sources whose
// activation admits its mana.
type costedFunder struct {
	tapSource
	admits map[uuid.UUID]bool
}

// fundsChain reports whether the funder's mana may pay every member of
// the chain `seq` of `costed`.
func (f costedFunder) fundsChain(costed []tapSource, seq []int) bool {
	for _, i := range seq {
		if !f.admits[costed[i].CardID] {
			return false
		}
	}
	return len(seq) > 0
}

// fundersSources is the funders as plain candidates, for the chain-length
// bound (minCostedChain), which a source counted too many times only
// lowers.
func fundersSources(funders []costedFunder) []tapSource {
	out := make([]tapSource, len(funders))
	for i, f := range funders {
		out[i] = f.tapSource
	}
	return out
}

// chainCard is the permanent at chain position o.
func (s *costedSolver) chainCard(o int) uuid.UUID {
	for _, src := range s.srcs {
		if src.pos == o {
			return src.CardID
		}
	}
	return uuid.Nil
}

// costedFundersLocked gathers the restricted candidates that may fund one
// or more of the costed candidates: for each costed permanent, the
// sources a gather under its activation's spend context admits that the
// plain gather did not (tapSource.Restricted). A permanent already among
// `ordinary` under the same ability is left out.
//
// Caller must hold g.mu.
func (g *Game) costedFundersLocked(p *Player, costed, ordinary []tapSource, excluded map[uuid.UUID]bool, keep func(tapSource) bool) []costedFunder {
	if p == nil || len(costed) == 0 {
		return nil
	}
	plain := make(map[string]bool, len(ordinary))
	for _, o := range ordinary {
		plain[o.CardID.String()+"|"+o.Ref] = true
	}
	var out []costedFunder
	index := map[string]int{}
	asked := map[uuid.UUID]bool{}
	for _, c := range costed {
		if asked[c.CardID] {
			continue
		}
		asked[c.CardID] = true
		card, ok := g.battlefieldCardLocked(c.CardID)
		if !ok || card == nil {
			continue
		}
		ctx := ManaSpendForAbility(*card)
		w := g.autoTapWishFor(p.ID, ctx, 0)
		for _, src := range gatherSources(g, p.ID, excluded, w, false) {
			if !src.Restricted || src.CardID == c.CardID {
				continue
			}
			key := src.CardID.String() + "|" + src.Ref
			if plain[key] || (keep != nil && !keep(src)) {
				continue
			}
			i, seen := index[key]
			if !seen {
				i = len(out)
				index[key] = i
				out = append(out, costedFunder{tapSource: src, admits: map[uuid.UUID]bool{}})
			}
			out[i].admits[c.CardID] = true
		}
	}
	return out
}

// searchCostedFundedLocked is searchCostedLocked with funders.
//
// Caller must hold g.mu.
func (g *Game) searchCostedFundedLocked(p *Player, pool ManaPool, costed, ordinary []tapSource, funders []costedFunder, cost ParsedCost, xValue int, wish *autoTapWish) (tapPlan, bool) {
	plan, ok, _, _ := searchCostedChainsFunded(costed, ordinary, floatingSources(pool), funders, cost, xValue, autoTapSpendBudget(g, p.ID, wish), AutoTapBudget, wish.keepColors())
	return plan, ok
}
