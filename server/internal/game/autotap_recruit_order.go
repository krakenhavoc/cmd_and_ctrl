package game

import (
	"slices"

	"github.com/google/uuid"
)

// recruitSortOnce switches genericRecruitOrder on; tests compare the
// recruit with it off.
var recruitSortOnce = true

// genericRecruitOrder is the generic recruit's order and hand-demand
// stamp (orderUnusedByGenericPreference, stampScarceDemand) for one
// recruitGeneric call that reads the hand (#6704), worked out without
// re-sorting every source for every source it recruits (#7126).
//
// Between two picks only `used`, the plan and each candidate's
// HandDemand change. Every other key of the order is fixed for the
// call, and the demand is the one key between them that moves. So the
// candidates are sorted once by the keys above the demand, then the
// keys below it, then their index (a stable sort's tie-break); before a
// pick the unused ones are walked in that order, and inside each run of
// equal keys-above-the-demand they are re-bucketed by demand, keeping
// their order. That is exactly the stable sort by (above, demand,
// below) that orderUnusedByGenericPreference does.
//
// The stamp is stampScarceDemand's with each permanent's colours and
// each candidate's permanent worked out once, so a pick costs no maps.
// TestGenericRecruitOrderAsSort holds both to the functions they stand
// in for, and TestRecruitGenericAsBefore the whole recruit to the one
// with recruitSortOnce off.
type genericRecruitOrder struct {
	perm      []int // per candidate: its permanent's dense index
	permOf    map[uuid.UUID]int
	colors    [][5]bool // per permanent: the colours any of its candidates makes
	free      [][5]bool // per permanent: the colours a candidate makes for nothing (#7920)
	ownSlots  []int     // per candidate
	sorted    []int     // candidates by (above, below, index)
	runStart  []bool    // per position in sorted: a new run of equal keys above the demand
	inPlan    []bool    // scratch, per permanent
	present   []bool    // scratch, per permanent
	slots     []int     // scratch, per permanent
	run       []int     // scratch: one run's unused candidates
	nextOrder []int
}

func newGenericRecruitOrder(sources []tapSource) *genericRecruitOrder {
	o := &genericRecruitOrder{
		perm:     make([]int, len(sources)),
		permOf:   make(map[uuid.UUID]int, len(sources)),
		ownSlots: make([]int, len(sources)),
	}
	for i := range sources {
		p, ok := o.permOf[sources[i].CardID]
		if !ok {
			p = len(o.colors)
			o.permOf[sources[i].CardID] = p
			o.colors = append(o.colors, [5]bool{})
			o.free = append(o.free, [5]bool{})
		}
		o.perm[i] = p
		for _, k := range sourceColorIdx(sources[i]) {
			o.colors[p][k] = true
			o.free[p][k] = o.free[p][k] || makesColourFree(sources[i])
		}
		o.ownSlots[i] = sources[i].ownSlots()
	}
	n := len(o.colors)
	o.inPlan, o.present, o.slots = make([]bool, n), make([]bool, n), make([]int, n)
	// permanentGenericTiers: the colours any of the permanent's
	// candidates makes, the same set sourceColorIdx reads, less those
	// outside the payer's commander identity (#8559).
	ranks := make([]genericRank, len(sources))
	for i := range sources {
		tier := genericColourCount(o.colors[o.perm[i]], sources[i].OffIdentity)
		ranks[i] = genericRankOf(i, sources[i], tier)
		// tap63 (#8560): lone changes from pick to pick, so the keys
		// sorted once leave it out; order's run sort applies it.
		ranks[i].lone = 0
	}
	o.sorted = make([]int, len(sources))
	for i := range o.sorted {
		o.sorted[i] = i
	}
	slices.SortStableFunc(o.sorted, func(a, b int) int {
		if c := cmpGenericAbove(ranks[a], ranks[b]); c != 0 {
			return c
		}
		return cmpGenericBelow(ranks[a], ranks[b])
	})
	o.runStart = make([]bool, len(sources))
	for k, i := range o.sorted {
		o.runStart[k] = k == 0 || cmpGenericAbove(ranks[o.sorted[k-1]], ranks[i]) != 0
	}
	return o
}

// stamp is stampScarceDemand(sources, used, plan, needs, deficit), whose
// comment gives the rule.
func (o *genericRecruitOrder) stamp(sources []tapSource, used []bool, plan tapPlan, needs []handNeed, deficit int) {
	clear(o.inPlan)
	clear(o.present)
	clear(o.slots)
	for _, t := range plan {
		if p, ok := o.permOf[t.CardID]; ok {
			o.inPlan[p] = true
		}
	}
	for i := range sources {
		p := o.perm[i]
		if used[i] || o.inPlan[p] {
			continue
		}
		o.present[p] = true
		o.slots[p] = max(o.slots[p], o.ownSlots[i])
	}
	var left, leftFree [5]int
	mana := -deficit
	for p, ok := range o.present {
		if !ok {
			continue
		}
		mana += o.slots[p]
		for k, has := range o.colors[p] {
			if has {
				left[k]++
			}
			if o.free[p][k] {
				leftFree[k]++
			}
		}
	}
	demand := demandPips(needs, max(mana, 0))
	for i := range sources {
		if used[i] {
			continue
		}
		n := 0
		for k, has := range o.colors[o.perm[i]] {
			if has && colourShort(demand[k], o.free[o.perm[i]][k], left[k], leftFree[k]) {
				n++
			}
		}
		sources[i].HandDemand = n
	}
}

// order is orderUnusedByGenericPreference(sources, used), read from the
// candidates' current HandDemand. The slice it returns is reused by the
// next call.
func (o *genericRecruitOrder) order(sources []tapSource, used []bool) []int {
	out := o.nextOrder[:0]
	flush := func() {
		if len(o.run) == 0 {
			return
		}
		// A stable sort by demand: the run is already in (below, index)
		// order.
		slices.SortStableFunc(o.run, func(a, b int) int {
			if d := sources[a].HandDemand - sources[b].HandDemand; d != 0 {
				return d
			}
			// tap63 (#8560): then genericRank's keep and lone, which
			// recruitGeneric re-stamps before each pick. The keys below
			// them keep the order the run was sorted in.
			if d := int(sources[a].Keep) - int(sources[b].Keep); d != 0 {
				return d
			}
			return sources[a].Lone - sources[b].Lone
		})
		out = append(out, o.run...)
		o.run = o.run[:0]
	}
	for k, i := range o.sorted {
		if o.runStart[k] {
			flush()
		}
		if !used[i] {
			o.run = append(o.run, i)
		}
	}
	flush()
	o.nextOrder = out
	return out
}

// demandPips is demandOf as an array: per colour (WUBRG), the most
// symbols of it any one of `needs` prints, counting only the cards whose
// mana value is at most `affordable` (every card when it is negative).
func demandPips(needs []handNeed, affordable int) [5]int {
	var demand [5]int
	for _, n := range needs {
		if affordable >= 0 && n.mv > affordable {
			continue
		}
		for k, c := range n.pips {
			demand[k] = max(demand[k], c)
		}
	}
	return demand
}
