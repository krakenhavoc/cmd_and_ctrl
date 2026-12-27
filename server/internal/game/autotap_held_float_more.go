package game

import "github.com/google/uuid"

// autotap_held_float_more.go — tap74, #8734. A source that makes two mana
// at once (a bounce land, a filter land funded by a land, a Signet chain)
// pays a two-mana cost exactly, and the held-cards steps never reach the
// plan that taps one more source so that the spare mana floats: the climb
// only leaves sources out, and the solver never overpays. Simic Growth
// Chamber paid Stratus Dancer's {1}{U} with its {G}, and stranded a held
// Elvish Mystic beside Mind Stone, where the Chamber and Mind Stone pay
// {1}{U} and float the {G} for it.
//
// floatOneMoreLocked solves once more for each held card that could be
// cast in this step (heldCard.now), for the payment's cost plus that
// card's coloured pips, and judges the plan against the payment's own
// cost, so the mana it leaves floating counts toward the held card (#7905,
// floatAfter). It is #7038's one more tap: at most one permanent more than
// the first plan, nothing else dearer (no more life, dear sources, energy,
// frozen sources or riders given up), and taken only when, with the mana
// it floats spent, it leaves strictly more held cards payable
// (heldScore.floatPayable) and no fewer payable from the untapped sources.
// It books only plain sources. No restricted one, since floatAfter reads
// what a source makes and not what its mana may be spent on (Ancient
// Ziggurat's mana floating toward a held Lightning Bolt). And no dear one
// (energy, life, a sacrifice, a once-a-turn ability), which stays a last
// resort (#6933).
//
// ORDERING ONLY, as every held-cards rule: the same candidates, a
// caller's locks and exclusions kept, and the plan still pays the cost it
// was asked for.

// floatOneMoreLocked is keepHeldCardsLocked's step after oneMoreTapLocked.
//
// Caller must hold g.mu.
func (g *Game) floatOneMoreLocked(j *heldJudge, controller uuid.UUID, short ParsedCost, excluded map[uuid.UUID]bool, wish *autoTapWish,
	sources []tapSource, best tapPlan, first heldThrift) tapPlan {
	score, spent := j.judge(best, sources)
	if score.floatPayable == len(j.held) || short.folded.n > 0 || short.LandDrops > 0 {
		return best
	}
	bound := first
	bound.taps++
	bound.rider = max(first.rider, spent.rider)
	var next tapPlan
	var nextScore heldScore
	var nextThrift heldThrift
	for _, h := range j.held {
		if !h.now || len(h.cost.Required) == 0 || h.cost.folded.n > 0 {
			continue
		}
		bigger := short
		bigger.Required = append(append([]ColorRequirement(nil), short.Required...), h.cost.Required...)
		alt, ok, _ := g.autoTapWishedDearLocked(controller, bigger, 0, excluded, wish)
		if !ok || !floatBooksPlainOnly(alt, sources) {
			continue
		}
		sc, th := j.judge(alt, sources)
		if sc.payable < score.payable || sc.floatPayable <= score.floatPayable || !th.noDearerThan(bound) {
			continue
		}
		if next == nil || sc.floatPayable > nextScore.floatPayable ||
			(sc.floatPayable == nextScore.floatPayable && (th.taps < nextThrift.taps || (th.taps == nextThrift.taps && sc.better(nextScore)))) {
			next, nextScore, nextThrift = alt, sc, th
		}
	}
	if next == nil {
		return best
	}
	return next
}

// floatBooksPlainOnly reports whether every source `plan` books is one
// the float step may lean on: found among the candidates, neither
// restricted nor dear.
func floatBooksPlainOnly(plan tapPlan, sources []tapSource) bool {
	for _, e := range plan {
		s, ok := sourceFor(sources, e)
		if !ok || s.Restricted || dearSource(s) {
			return false
		}
	}
	return true
}
