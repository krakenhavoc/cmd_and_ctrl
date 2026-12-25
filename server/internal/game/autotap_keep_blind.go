package game

// autotap_keep_blind.go — tap46: the held-cards check's start from the
// plan the planner makes with every Keep rank cleared.

import "github.com/google/uuid"

// keepBlindHeldLocked is keepHeldCardsLocked's last start (tap46): when
// the plan still leaves a held card unpayable, or the payable ones not
// castable together, it also climbs from the plan the planner makes with
// every Keep rank cleared, and takes that one when the held-cards judge
// ranks it higher and it spends nothing `first` did not.
//
// The planner leaves a Keep source (#6690: Mind Stone, a utility land, a
// mana creature) for last, so a plan that taps one is reached only by
// a move that puts it in, and the climb and the swap move one permanent
// at a time. With Plateau, an Island, Volcanic Island and Mind Stone
// paying a {1}{R} beside a held {1}{W} and {1}{U}, the plan is Plateau
// and the Island, which leaves only the {1}{U} payable. Swapping in Mind
// Stone for either land, or Volcanic Island for either, leaves one card
// payable too, so neither step moved. Volcanic Island and Mind Stone pay
// it and leave both payable: two swaps away, and where a Wastes stands in
// for the Mind Stone the planner takes it first.
//
// Held cards rank above Keep (heldScore.better), so this only reaches
// the plan that rule already prefers. ORDERING ONLY, as the climb: the
// same cost from the same candidates, a caller's locks and exclusions
// kept, the plan carried out on a clone first by the caller.
//
// Caller must hold g.mu.
func (g *Game) keepBlindHeldLocked(j *heldJudge, controller uuid.UUID, short ParsedCost, excluded map[uuid.UUID]bool, wish *autoTapWish,
	held []heldCard, sources []tapSource, best tapPlan, first heldThrift) tapPlan {
	bestScore, _ := j.judge(best, sources)
	if bestScore.payable >= len(held) && bestScore.together >= bestScore.payable {
		return best
	}
	keeps := false
	for _, s := range sources {
		if s.Keep != keepPlain && !best.hasCard(s.CardID) {
			keeps = true
			break
		}
	}
	if !keeps {
		return best
	}
	alt, ok, _ := g.autoTapWishedDearOrderLocked(controller, short, 0, excluded, wish, true)
	if !ok {
		return best
	}
	if overshoots(alt, sources, short) {
		alt = g.trimOwnLocked(j, controller, short, excluded, wish, sources, alt)
	}
	altScore, altThrift := j.judge(alt, sources)
	if !altThrift.noDearerThan(first) {
		return best
	}
	alt, altScore = g.climbHeldLocked(j, controller, short, excluded, wish, sources, alt, altScore,
		func(_ heldScore, th heldThrift) bool { return th.noDearerThan(first) },
		func(a heldScore, _ heldThrift, b heldScore, _ heldThrift) bool { return a.better(b) })
	if !altScore.better(bestScore) {
		return best
	}
	return alt
}
