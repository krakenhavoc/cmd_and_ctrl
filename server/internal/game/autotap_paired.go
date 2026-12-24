package game

import "github.com/google/uuid"

// autotap_paired.go — #7326, ADR 0093's amendment of 2026-12-23: one
// payment may tap a permanent for mana and then sacrifice it for more.
//
// The Ramos artifacts have "{T}: Add <c>" and "Sacrifice this artifact:
// Add <c>". Nothing about the first payment stops the second, so by hand
// an untapped one is two mana. ADR 0093 Decision 6 makes one permanent's
// candidates alternatives (tapPlan.hasCard), which is right for two {T}
// rows and wrong for this pair.
//
// # Which rows pair
//
// By shape (manaPairRowOf, stamped on tapSource.Pair by the gather): a {T}
// row that leaves its permanent on the battlefield, and a row whose cost
// sacrifices the permanent and has no {T}. The second must read nothing
// the first can change (a gate, counters, a computed output), so a plan
// the enumerator offers is one the executor can carry out. Two {T} rows,
// or two rows that sacrifice the permanent, stay alternatives. So does a
// row that owes mana: the costed chain runs after every ordinary entry,
// so a costed {T} would come after the sacrifice.
//
// # When
//
// The pair is asked for only when the planner, ordinary and costed, has
// found no plan (autoTapPairedLocked). So every payment that had a plan
// keeps it, and nothing the planner spared before is sacrificed. Among
// paired plans, each sacrifice is dropped again when the rest still pays.
//
// # How
//
// The sacrifice row goes into the solve under an ID of its own
// (pairAlias), so the solvers see two sources and need no change; the plan
// is mapped back afterwards, every paired sacrifice behind the taps. The
// search is one more solve of the same size, not a product over pairs,
// and a board with no pair never starts it (autoTapWish.pairs).

// manaPairRow is the part a mana ability can play in a pair.
type manaPairRow uint8

const (
	pairNone manaPairRow = iota
	// pairTap is a {T} row that leaves the permanent on the battlefield.
	pairTap
	// pairSacrifice is a sacrifice-this row with no {T}.
	pairSacrifice
)

// manaPairRowOf is the part `ab` can play in a pair.
func manaPairRowOf(ab *ManaAbilityShape) manaPairRow {
	if ab.ExileSelf || ab.ReturnSelf {
		return pairNone
	}
	switch {
	case ab.TapCost && !ab.SacrificeCost:
		return pairTap
	case ab.SacrificeCost && !ab.TapCost &&
		ab.Condition == nil && ab.RemoveCounters == nil &&
		ab.ProducedFunc == nil && ab.ProducedForPaid == nil && ab.DerivedMatch == nil:
		return pairSacrifice
	}
	return pairNone
}

// pairAlias is the ID a paired sacrifice row is solved under. Its own
// inverse.
func pairAlias(id uuid.UUID) uuid.UUID {
	for i := range id {
		id[i] ^= 0xff
	}
	return id
}

// pairedPermanents is the permanents with both rows of a pair among
// `sources`; nil for none.
func pairedPermanents(sources []tapSource) map[uuid.UUID]bool {
	var sac map[uuid.UUID]bool
	for i := range sources {
		if sources[i].Pair == pairSacrifice {
			if sac == nil {
				sac = map[uuid.UUID]bool{}
			}
			sac[sources[i].CardID] = true
		}
	}
	if sac == nil {
		return nil
	}
	var out map[uuid.UUID]bool
	for i := range sources {
		if sources[i].Pair == pairTap && sac[sources[i].CardID] {
			if out == nil {
				out = map[uuid.UUID]bool{}
			}
			out[sources[i].CardID] = true
		}
	}
	return out
}

// pairedManaLeft is the mana the pairs among `sources` add beyond each
// permanent's largest row, which is what manaLeftSplit counts: the smaller
// of the two rows. A permanent in `planned` has at most one row left.
func pairedManaLeft(planned map[uuid.UUID]bool, sources []tapSource) int {
	pairs := pairedPermanents(sources)
	if pairs == nil {
		return 0
	}
	tap, sac := map[uuid.UUID]int{}, map[uuid.UUID]int{}
	for i := range sources {
		s := &sources[i]
		if !pairs[s.CardID] || planned[s.CardID] || s.Restricted {
			continue
		}
		switch s.Pair {
		case pairTap:
			tap[s.CardID] = max(tap[s.CardID], len(s.Slots))
		case pairSacrifice:
			sac[s.CardID] = max(sac[s.CardID], len(s.Slots))
		}
	}
	n := 0
	for id, t := range tap {
		n += min(t, sac[id])
	}
	return n
}

// dropTapped filters `sources` down to what is left once the permanents in
// w.tapped have been tapped: their {T} rows go, and their other rows stay.
func (w *autoTapWish) dropTapped(sources []tapSource) []tapSource {
	if w == nil || len(w.tapped) == 0 {
		return sources
	}
	out := sources[:0]
	for _, s := range sources {
		if s.Taps && w.tapped[s.CardID] {
			continue
		}
		out = append(out, s)
	}
	return out
}

// notePairs records that a gather under this wish met a pair, so a payment
// on a board with none never asks for a paired plan.
func (w *autoTapWish) notePairs(sources []tapSource) {
	if w != nil && !w.pairs && pairedPermanents(sources) != nil {
		w.pairs = true
	}
}

// pairedAsk is one question to autoTapPairedLocked.
type pairedAsk struct {
	// shorts are what the ordinary planner is asked to pay, in order:
	// `cost` less what the floating pool covers (poolShortfalls).
	shorts []ParsedCost
	// cost and xValue are the whole cost, which a costed plan pays from
	// `pool` as well. p is nil for a caller that plans no costed source.
	p      *Player
	pool   ManaPool
	cost   ParsedCost
	xValue int
	// probe asks only whether a plan exists, so its sacrifices are not
	// weighed.
	probe bool
}

// autoTapPairedLocked plans `ask` with the rows of each pair bookable
// together. The caller has found no plan without them. It returns the plan
// and the cost it pays. Read-only.
//
// Caller must hold g.mu.
func (g *Game) autoTapPairedLocked(controller uuid.UUID, ask pairedAsk, excluded map[uuid.UUID]bool, wish *autoTapWish) (tapPlan, ParsedCost, bool) {
	if wish == nil || !wish.pairs || ask.cost.requiredCount() >= AutoTapBudget {
		return nil, ParsedCost{}, false
	}
	sources := gatherWishedSources(g, controller, excluded, wish)
	pairs := pairedPermanents(sources)
	if pairs == nil {
		return nil, ParsedCost{}, false
	}
	sources = splitPairs(sources, pairs)
	sortTapSources(sources)
	var costed, plain []tapSource
	if ask.p != nil && !g.producesManaReplacementsExistLocked() {
		cw := wish.withoutRestricted()
		for _, s := range netPositiveCosted(gatherSources(g, controller, excluded, cw, true)) {
			// Its chain would tap the permanent after the sacrifice.
			if !pairs[s.CardID] {
				costed = append(costed, s)
			}
		}
		if len(costed) > 0 {
			plain = splitPairs(gatherWishedSources(g, controller, excluded, cw), pairs)
			sortTapSources(costed)
			sortTapSources(plain)
		}
	}
	solve := func(without map[uuid.UUID]bool) (tapPlan, ParsedCost, bool) {
		keep := func(s tapSource) bool { return !without[s.CardID] }
		srcs := keepSources(sources, keep)
		for _, short := range ask.shorts {
			short = short.unfolded()
			if planCannotExist(srcs, short, 0, true) {
				continue
			}
			if plan, ok := g.solveTapPlanLocked(controller, srcs, short, 0, wish); ok {
				return plan, short, true
			}
		}
		if len(costed) == 0 {
			return nil, ParsedCost{}, false
		}
		whole, ord := ask.cost.unfolded(), keepSources(plain, keep)
		all := append(append(append([]tapSource(nil), costed...), ord...), floatingSources(ask.pool)...)
		if planCannotExist(all, whole, ask.xValue, false) {
			return nil, ParsedCost{}, false
		}
		plan, ok, _ := g.searchCostedLocked(ask.p, ask.pool, costed, ord, whole, ask.xValue, wish)
		return plan, whole, ok
	}
	plan, paid, ok := solve(nil)
	if !ok {
		return nil, ParsedCost{}, false
	}
	if !ask.probe {
		// A sacrifice is a last resort: leave each paired one out in turn,
		// and keep it out when the rest still pays.
		without := map[uuid.UUID]bool{}
		for _, e := range plan {
			if !pairs[pairAlias(e.CardID)] || !plan.hasCard(e.CardID) {
				continue
			}
			without[e.CardID] = true
			if less, lessPaid, lok := solve(without); lok {
				plan, paid = less, lessPaid
			} else {
				delete(without, e.CardID)
			}
		}
	}
	return joinPairs(plan, pairs), paid, true
}

// splitPairs is `sources` with the sacrifice row of each permanent in
// `pairs` under its alias, so a solver may book it beside the {T} row. It
// writes in place.
func splitPairs(sources []tapSource, pairs map[uuid.UUID]bool) []tapSource {
	for i := range sources {
		if sources[i].Pair == pairSacrifice && pairs[sources[i].CardID] {
			sources[i].CardID = pairAlias(sources[i].CardID)
		}
	}
	return sources
}

// joinPairs is a solved plan with the aliases mapped back, and each
// aliased sacrifice moved behind the other ordinary entries: the permanent
// is tapped before it is sacrificed. The costed chain stays last, since
// the sacrifice's mana may fund it.
func joinPairs(plan tapPlan, pairs map[uuid.UUID]bool) tapPlan {
	var taps, sacrifices, chain tapPlan
	for _, e := range plan {
		for i, f := range e.FundedBy {
			if real := pairAlias(f.Source); pairs[real] {
				e.FundedBy[i].Source = real
			}
		}
		real := pairAlias(e.CardID)
		switch {
		case e.Costed:
			chain = append(chain, e)
		case pairs[real]:
			e.CardID = real
			sacrifices = append(sacrifices, e)
		default:
			taps = append(taps, e)
		}
	}
	return append(append(taps, sacrifices...), chain...)
}

// mergePairedEntries folds the entries of a permanent the plan taps and then
// sacrifices into one, at the tap: the preview lists each source once.
func mergePairedEntries(entries []AutoTapPlanEntry) []AutoTapPlanEntry {
	at := make(map[uuid.UUID]int, len(entries))
	out := entries[:0]
	for _, e := range entries {
		i, seen := at[e.CardID]
		if !seen {
			at[e.CardID] = len(out)
			out = append(out, e)
			continue
		}
		o := &out[i]
		o.Taps, o.Sacrifices = o.Taps || e.Taps, o.Sacrifices || e.Sacrifices
		o.Life, o.Damage, o.Energy = o.Life+e.Life, o.Damage+e.Damage, o.Energy+e.Energy
	}
	return out
}
