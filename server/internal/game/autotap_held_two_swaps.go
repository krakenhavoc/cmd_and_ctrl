package game

import "github.com/google/uuid"

// swapTwoHeldLocked is keepHeldCardsLocked's step after the one-for-one
// swap (tap59, #8443): when `best` still strands a held card that the
// untapped board could pay for, it tries the plans that tap two planned
// permanents fewer and two named unplanned permanents instead, and takes
// the one the held-cards judge ranks highest while it beats `best` and
// spends nothing `first` did not.
//
// The climb and the swap move only to a plan better than the one they
// stand on, so a better plan two changes away is missed when every plan
// one change away scores worse or the same. Paying {1}{U}{U} from Plains,
// Underground Sea, Tundra, Island and Swamp with {U}, {U}{W} and {B} held,
// the planner taps Plains, Underground Sea and Island and strands {U}{W};
// the Swamp in the Plains' place leaves Plains and Tundra, which strands
// {B}, so the swap stops. Swamp and Tundra in for Plains and Underground
// Sea leave both, and each held card is payable.
//
// Bounded: it runs only when a held card is stranded that nothing tapped
// would strand, an unplanned permanent comes in only if it makes a colour
// a held card needs, permanents of one name are one choice, and it tries
// at most heldSearchCap pairs. One pass: it does not climb from the plan
// it takes, the steps after it do.
//
// Ordering only, as the swap: the same cost from the same candidates, a
// caller's locks and exclusions kept, the plan carried out on a clone
// first by the caller.
//
// Caller must hold g.mu.
func (g *Game) swapTwoHeldLocked(j *heldJudge, controller uuid.UUID, short ParsedCost, excluded map[uuid.UUID]bool, wish *autoTapWish,
	sources []tapSource, best tapPlan, first heldThrift) tapPlan {
	bestScore, _ := j.judge(best, sources)
	if bestScore.payable == len(j.held) {
		return best
	}
	if ceiling, _ := j.judge(nil, sources); bestScore.payable >= ceiling.payable {
		return best
	}
	var need [5]bool
	for _, h := range j.held {
		for k, ok := range h.colors {
			need[k] = need[k] || ok
		}
	}
	planned := make(map[uuid.UUID]bool, len(best))
	for _, e := range best {
		planned[e.CardID] = true
	}
	// The unplanned candidates that make a needed colour, one per name,
	// and every unplanned candidate.
	var ins []tapSource
	seenIn := map[string]bool{}
	var unplanned []uuid.UUID
	seenID := map[uuid.UUID]bool{}
	for _, s := range sources {
		if planned[s.CardID] || excluded[s.CardID] || seenID[s.CardID] {
			continue
		}
		seenID[s.CardID] = true
		unplanned = append(unplanned, s.CardID)
		makesNeeded := false
		for _, k := range sourceColorIdx(s) {
			makesNeeded = makesNeeded || need[k]
		}
		if name := g.sourceNameLocked(s.CardID); makesNeeded && !seenIn[name] {
			seenIn[name] = true
			ins = append(ins, s)
		}
	}
	if len(ins) < 2 {
		return best
	}
	// The planned permanents, one per name, leaving the ones the cast
	// sacrifices (ADR 0135 §4), which leave anyway.
	var outs []plannedTap
	seenOut := map[string]bool{}
	for _, e := range best {
		if full, named := excluded[e.CardID]; named && !full {
			continue
		}
		if name := g.sourceNameLocked(e.CardID); !seenOut[name] {
			seenOut[name] = true
			outs = append(outs, e)
		}
	}
	if len(outs) < 2 {
		return best
	}
	var next tapPlan
	var nextScore heldScore
	tries := 0
	for a := 0; a < len(outs) && tries < heldSearchCap; a++ {
		for b := a + 1; b < len(outs) && tries < heldSearchCap; b++ {
			outNames := map[string]bool{g.sourceNameLocked(outs[a].CardID): true, g.sourceNameLocked(outs[b].CardID): true}
			for c := 0; c < len(ins) && tries < heldSearchCap; c++ {
				for d := c + 1; d < len(ins) && tries < heldSearchCap; d++ {
					in1, in2 := ins[c].CardID, ins[d].CardID
					if outNames[g.sourceNameLocked(in1)] || outNames[g.sourceNameLocked(in2)] {
						continue
					}
					tries++
					ex := make(map[uuid.UUID]bool, len(excluded)+len(unplanned)+2)
					for id, full := range excluded {
						ex[id] = full
					}
					for _, id := range unplanned {
						if id != in1 && id != in2 {
							ex[id] = true
						}
					}
					ex[outs[a].CardID], ex[outs[b].CardID] = true, true
					alt, ok, _ := g.autoTapWishedDearLocked(controller, short, 0, ex, wish)
					if !ok {
						continue
					}
					sc, th := j.judge(alt, sources)
					if !th.noDearerThan(first) || !sc.better(bestScore) {
						continue
					}
					if next == nil || sc.better(nextScore) {
						next, nextScore = alt, sc
					}
				}
			}
		}
	}
	if next != nil {
		return next
	}
	return best
}
