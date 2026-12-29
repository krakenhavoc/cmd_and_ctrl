package game

import (
	"slices"

	"github.com/google/uuid"
)

// autotap_held_subset.go — tap60 (#8466): the finished payment strands a
// held card that a payment tapping a different set of permanents keeps,
// and that set is more than one choice away from every plan the steps
// before this one try.
//
// The costed planner books the first costed source it meets, and its
// retries (betterCostedLocked's leave-outs, unstrandCostedLocked,
// #6779's retry without dear sources) change one choice at a time. A
// bounce land's spare mana funding a Signet, or one filter land funding
// another, is two choices at once: which costed source, and what funds
// it. Paying {2}{B} from Mystic Gate, Talisman of Dominance, Azorius
// Chancery and Orzhov Signet with {1}{B} and {U}{W} held, the plan funded
// the Signet from the Gate's {C} and tapped the Talisman for {C}; the
// Chancery alone funds the Signet, in two taps, and leaves the Gate and
// the Talisman for both held cards (tap59's audit, seed 593 board 2579).
//
// So this step asks the planners for a payment from each small set of
// permanents in turn, each set planned with every other permanent left
// out, and takes the one the held-cards judge ranks highest when it
// leaves more held cards payable than the finished plan.
//
// Bounded: it runs only while a held card is stranded that the untapped
// board could pay for. A set is never larger than the permanents the
// finished plan taps, permanents of one name are one choice, a set that
// cannot make as much mana as the cost asks for is not solved, and it
// solves at most heldSearchCap sets, the smallest first and, among sets
// of a size, those sharing most with the finished plan first.
//
// Ordering only, as every held-card step (#1212): the same cost from a
// subset of the same candidates, nothing spent that the finished plan
// does not spend (heldThrift.noDearerThan, so no Treasure, life or tap
// more), a caller's locks and exclusions kept, and the plan carried out
// on a clone first by the caller (planFundsLocked).

// subsetEnumCap bounds the sets the step lists before it solves any: a
// board with more than this many of the cheap shapes it could try is
// left to the steps before it.
const subsetEnumCap = 4096

// heldSubsetLocked is the step above for the plan autoTapTopUpMemoLocked
// settled on. `plan` pays `short` (an ordinary plan) or `cost` (a costed
// one). It returns the better plan and the cost it pays, or false.
//
// Caller must hold g.mu.
func (g *Game) heldSubsetLocked(p *Player, plan tapPlan, cost ParsedCost, xValue int, excluded map[uuid.UUID]bool, wish *autoTapWish) (tapPlan, ParsedCost, bool) {
	if p == nil || len(plan) == 0 || g.producesManaReplacementsExistLocked() {
		return nil, ParsedCost{}, false
	}
	held := wish.heldCards(g, p.ID)
	if len(held) == 0 {
		return nil, ParsedCost{}, false
	}
	costed := netPositiveCosted(gatherSources(g, p.ID, excluded, wish.withoutRestricted(), true))
	ordinary := gatherWishedSources(g, p.ID, excluded, wish)
	all := append(append([]tapSource(nil), ordinary...), costed...)
	j := &heldJudge{g: g, wish: wish, controller: p.ID, held: held, lands: wish.landDropColors(g, p.ID), base: excluded, paid: paidWithX(cost, xValue),
		sources: heldSourceMemo(g, wish)}
	bestScore, first := j.judge(plan, all)
	if bestScore.payable == len(held) {
		return nil, ParsedCost{}, false
	}
	if ceiling, _ := j.judge(nil, all); ceiling.payable <= bestScore.payable {
		return nil, ParsedCost{}, false
	}
	k := plannedPermanents(plan)
	sets := g.heldSubsetsLocked(plan, ordinary, costed, excluded, k, cost.SettleX(xValue).ManaValue()-p.ManaPool.Total())
	if len(sets) == 0 {
		return nil, ParsedCost{}, false
	}
	var cands []uuid.UUID
	seen := map[uuid.UUID]bool{}
	for _, s := range all {
		if !seen[s.CardID] && s.CardID != uuid.Nil {
			seen[s.CardID] = true
			cands = append(cands, s.CardID)
		}
	}
	short := cost
	var next tapPlan
	var nextScore heldScore
	floor := bestScore.payable
	solves := 0
	for _, set := range sets {
		if solves >= heldSearchCap {
			break
		}
		in := make(map[uuid.UUID]bool, len(set))
		for _, id := range set {
			in[id] = true
		}
		ex := make(map[uuid.UUID]bool, len(excluded)+len(cands))
		for id, full := range excluded {
			ex[id] = full
		}
		for _, id := range cands {
			if !in[id] {
				ex[id] = true
			}
		}
		solves++
		alt, ok := g.autoTapCostedLocked(p, cost, xValue, ex, wish)
		if !ok && p.ManaPool.Total() == 0 {
			// A set of plain permanents only: the costed planner books a
			// costed ability in every plan. Asked only with nothing
			// floating, as it pays the whole cost and the pool would be
			// left over.
			alt, ok, _ = g.autoTapWishedDearLocked(p.ID, cost.SettleX(xValue), 0, ex, wish)
		}
		if !ok {
			continue
		}
		if plannedPermanents(alt) > k {
			continue
		}
		sc, th := j.judge(alt, all)
		if sc.payable <= floor || !th.noDearerThan(first) {
			continue
		}
		if next == nil || sc.better(nextScore) {
			next, nextScore = alt, sc
		}
		if nextScore.payable == len(held) {
			break
		}
	}
	if next == nil {
		return nil, ParsedCost{}, false
	}
	return next, short, true
}

// heldSubsetsLocked lists the sets of permanents heldSubsetLocked
// solves, in the order it solves them: one permanent per name and count,
// at most `k` of them, each set able to make at least `need` mana, the
// smallest first and then those sharing most with `plan`. Nil when the
// board has more than subsetEnumCap such sets.
//
// Caller must hold g.mu.
func (g *Game) heldSubsetsLocked(plan tapPlan, ordinary, costed []tapSource, excluded map[uuid.UUID]bool, k, need int) [][]uuid.UUID {
	// The most mana each permanent nets: an ordinary row's slots, a
	// costed row's slots less what it owes.
	most := map[uuid.UUID]int{}
	add := func(s tapSource, owes int) {
		if s.CardID == uuid.Nil || excluded[s.CardID] || s.Doomed || dearSource(s) {
			return
		}
		n := -owes
		for _, slot := range s.Slots {
			m := 1
			for _, a := range slot.Amounts {
				m = max(m, a)
			}
			n += m
		}
		if cur, ok := most[s.CardID]; !ok || n > cur {
			most[s.CardID] = n
		}
	}
	for _, s := range ordinary {
		add(s, 0)
	}
	for _, s := range costed {
		add(s, s.Cost.ManaValue())
	}
	// Permanents of one name are one choice, taken from the front.
	type kind struct {
		ids  []uuid.UUID
		most int
	}
	byName := map[string]int{}
	var kinds []kind
	var order []uuid.UUID
	for id := range most {
		order = append(order, id)
	}
	// Battlefield order, so a set names the same permanents every time.
	pos := map[uuid.UUID]int{}
	for i, c := range g.Battlefield.Cards {
		pos[c.InstanceID] = i
	}
	slices.SortFunc(order, func(a, b uuid.UUID) int { return pos[a] - pos[b] })
	for _, id := range order {
		name := g.sourceNameLocked(id)
		i, ok := byName[name]
		if !ok {
			i = len(kinds)
			byName[name] = i
			kinds = append(kinds, kind{})
		}
		kinds[i].ids = append(kinds[i].ids, id)
		kinds[i].most = max(kinds[i].most, most[id])
	}
	planned := map[uuid.UUID]bool{}
	for _, e := range plan {
		planned[e.CardID] = true
	}
	type set struct {
		ids    []uuid.UUID
		shared int
	}
	var sets []set
	counts := make([]int, len(kinds))
	var walk func(i, size, mana int) bool
	walk = func(i, size, mana int) bool {
		if i == len(kinds) {
			if size == 0 || mana < need {
				return true
			}
			var ids []uuid.UUID
			shared := 0
			for ki, n := range counts {
				for _, id := range kinds[ki].ids[:n] {
					ids = append(ids, id)
					if planned[id] {
						shared++
					}
				}
			}
			sets = append(sets, set{ids, shared})
			return len(sets) <= subsetEnumCap
		}
		for n := 0; n <= len(kinds[i].ids) && size+n <= k; n++ {
			counts[i] = n
			if !walk(i+1, size+n, mana+n*kinds[i].most) {
				return false
			}
		}
		counts[i] = 0
		return true
	}
	if !walk(0, 0, 0) {
		return nil
	}
	slices.SortStableFunc(sets, func(a, b set) int {
		if len(a.ids) != len(b.ids) {
			return len(a.ids) - len(b.ids)
		}
		return b.shared - a.shared
	})
	out := make([][]uuid.UUID, len(sets))
	for i, s := range sets {
		out[i] = s.ids
	}
	return out
}
