package game

// autotap_held_disjoint.go — tap49 (#8212): the held-cards check's start from
// the plan the planner makes with every permanent the first plan taps
// left out.

import "github.com/google/uuid"

// disjointHeldLocked is asked after keepHeldCardsLocked: when `plan`
// still leaves a held card unpayable, or the payable ones not castable
// together, it plans the same cost once more with every permanent `plan`
// taps left out, climbs from that plan, and takes it when the held-cards
// judge ranks it higher and it spends nothing `plan` did not (no more
// taps, Treasures, life or the like: heldThrift.noDearerThan). It is
// skipped, as the swap is, when the plan already leaves as many held
// cards payable (and payable together) as the untapped board could, and
// it climbs only from a plan that already scores better.
//
// The climb and the swap move one permanent at a time, and a move only
// counts when it scores better. Under Vorinclex, Voice of Hunger, Simic
// Guildgate and Thornwood Falls make two mana each and paid a {3}{G},
// which left Llanowar Elves and Priest of Titania: green only, so a held
// {2}{U}{U} and {1}{U} could not be cast. Swapping either land for either
// creature leaves a land and a creature, which pays for no more held
// cards than before, so neither step moved; and the lands have different
// names, so the climb's twins rule (tapaudit8) does not leave both out at
// once. The two creatures pay the {3}{G} themselves and leave both lands
// for the blue cards: every planned permanent away, and no single step
// on the way scores better.
//
// Held cards rank above Keep (heldScore.better), so this only reaches a
// plan that rule already prefers. ORDERING ONLY, as the climb (ADR
// 0136): the same cost from the same candidates, a caller's locks and
// exclusions kept, and the caller carries the plan out on a clone first
// (planFundsLocked).
//
// Caller must hold g.mu.
func (g *Game) disjointHeldLocked(controller uuid.UUID, plan tapPlan, short ParsedCost, excluded map[uuid.UUID]bool, wish *autoTapWish) tapPlan {
	if len(plan) == 0 {
		return plan
	}
	held := wish.heldCards(g, controller)
	if len(held) == 0 {
		return plan
	}
	sources := gatherWishedSources(g, controller, excluded, wish)
	j := &heldJudge{g: g, wish: wish, controller: controller, held: held, lands: wish.landDropColors(g, controller), base: excluded,
		sources: heldSourceMemo(g, wish), paid: &short}
	score, spent := j.judge(plan, sources)
	if score.payable >= len(held) && score.together >= score.payable {
		return plan
	}
	// As the swap's: when the plan already leaves as many held cards
	// payable, and payable together, as the untapped board could pay for
	// with nothing tapped, no other plan does better.
	if ceiling, _ := j.judge(nil, sources); score.payable >= ceiling.payable && score.together >= ceiling.together {
		return plan
	}
	ex := make(map[uuid.UUID]bool, len(excluded)+len(plan))
	for id, full := range excluded {
		ex[id] = full
	}
	for _, e := range plan {
		// A permanent the cast sacrifices (ADR 0135 §4) leaves anyway, so
		// the other plan may still tap it for mana.
		if full, named := excluded[e.CardID]; named && !full {
			continue
		}
		ex[e.CardID] = true
	}
	alt, ok, _ := g.autoTapWishedDearLocked(controller, short, 0, ex, wish)
	if !ok {
		return plan
	}
	altScore, altSpent := j.judge(alt, sources)
	if !altSpent.noDearerThan(spent) || !altScore.better(score) {
		return plan
	}
	// It already scores better; the climb from it only finds a better one
	// still, so it is asked only here, where it is rare.
	alt, altScore = g.climbHeldLocked(j, controller, short, excluded, wish, sources, alt, altScore,
		func(_ heldScore, th heldThrift) bool { return th.noDearerThan(spent) },
		func(a heldScore, _ heldThrift, b heldScore, _ heldThrift) bool { return a.better(b) })
	if !altScore.better(score) {
		return plan
	}
	return alt
}
