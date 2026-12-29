package game

import (
	"strings"

	"github.com/google/uuid"
)

// autotap_costed_better.go — the costed fallback weighed as the ordinary
// plan is.
//
// When no plan from the sources that owe nothing pays, the payment takes
// the costed planner's plan (#2455): the shortest Signet chain, funded
// from whichever source its order meets first. The checks an ordinary
// plan gets never ran on it: #6834's Keep retry, #6857's held cards and
// #6933's overshoot. So the tapper's audit found, on boards with two
// Signets (#6988), a mana creature tapped for the {1} a second Signet in the chain
// would have paid (The Ur-Dragon beside Llanowar Elves and Birds of
// Paradise), the land a held card needed spent funding a Signet another
// Signet could fund (Mulldrifter beside Command Tower with Llanowar Elves
// held), and Sol Ring funding a Signet and floating a {C} where an Island
// paid in full (Nature's Lore, Nightmare Shepherd).
//
// betterCostedLocked is that check for the fallback: once the costed
// planner has a plan, it tries the costed plans with one more of the
// planned permanents left out, one at a time from the best so far (a
// hill-climb of at most heldSearchCap plans, as keepHeldCardsLocked's),
// plus the plan with every Keep and dear candidate left out (#6834's
// filter). It takes one that scores better on heldScore (more held cards
// payable, then fewer Keep sources tapped, then more mana left to make,
// counting a Signet left by its net gain) and spends nothing the first
// plan did not (heldThrift.noDearerThan: no Treasure, life, card, energy
// or once-a-turn ability more, and no more taps).
//
// ORDERING ONLY, the bound every planner preference has (#1212): the
// alternatives pay the same cost from the same candidates, the caller's
// locks and exclusions stay excluded, the affordability probe skips it,
// and the payer carries a changed plan out on a clone first
// (planFundsLocked), so a payment that was funded stays funded.

// betterCostedLocked returns a costed plan for `cost` that leaves the
// player better placed than `plan`, or false when there is none.
//
// Caller must hold g.mu.
func (g *Game) betterCostedLocked(p *Player, plan tapPlan, cost ParsedCost, xValue int, excluded map[uuid.UUID]bool, wish *autoTapWish) (tapPlan, bool) {
	if p == nil || len(plan) == 0 || g.producesManaReplacementsExistLocked() {
		return nil, false
	}
	costed := netPositiveCosted(gatherSources(g, p.ID, excluded, wish.withoutRestricted(), true))
	ordinary := gatherWishedSources(g, p.ID, excluded, wish)
	all := append(append([]tapSource(nil), ordinary...), costed...)
	j := &heldJudge{g: g, wish: wish, controller: p.ID, held: wish.heldCards(g, p.ID), lands: wish.landDropColors(g, p.ID), base: excluded, paid: paidWithX(cost, xValue),
		sources: heldSourceMemo(g, wish)}

	score := func(c tapPlan) (heldScore, heldThrift) {
		sc, th := j.judge(c, all)
		// judge counts each untapped source's own mana; a Signet left
		// is worth its net gain only when the mana left can fund it.
		// As in judge (#7033), a dear source that makes one mana (a
		// painland's {G}) has no surplus to lean on, so beside it mana
		// left still counts (#7093); noDearerThan keeps the alternative
		// from spending more of it.
		sc.left = 0
		if !leansOnBigDear(c, all) {
			sc.left = manaLeftAfter(c, ordinary, costed)
		}
		// follow4 (#7248): last, the plan that leaves the plain sources
		// making more colours, as the generic recruit's order does
		// (#2278). Funding Darkwater Catacombs in a plain source's place
		// left the Island and tapped Watery Grave (seed 49506 r11), and
		// funding Shadowblood Ridge left a Swamp and tapped Steam Vents
		// (49807 r9): each leaves one mana to make, so the climb kept
		// whichever plan it met first.
		sc.colours = coloursLeftAfter(c, ordinary)
		return sc, th
	}
	best := plan
	bestScore, firstThrift := score(plan)
	// tap65 (#8556): and only when every held card stays payable without
	// life or a Treasure, as keepHeldCardsLocked's early return asks of
	// life: a plan that funds Twilight Mire from Watery Grave's {B} and
	// leaves a held {U} to Mana Confluence is climbed.
	if bestScore.payable == len(j.held) && bestScore.free == bestScore.payable && bestScore.keep == 0 && !costedOvershoots(plan, all, cost, xValue) && !unplannedCostedBeside(plan, costed, excluded) {
		return nil, false
	}

	tries := 0
	consider := func(c tapPlan, ok bool) {
		tries++
		if !ok || samePlan(c, best) {
			return
		}
		sc, th := score(c)
		if !th.noDearerThan(firstThrift) || !costedTrimBetter(sc, c, bestScore, best) {
			return
		}
		best, bestScore = c, sc
	}
	// #6834's filter first: no Keep and no dear candidate at all.
	consider(g.autoTapCostedKeepingLocked(p, cost, xValue, excluded, wish, plainSource))

	left := map[uuid.UUID]bool{}
	for improved := true; improved && tries < heldSearchCap; {
		improved = false
		var nextPlan tapPlan
		var nextScore heldScore
		var nextOut []uuid.UUID
		seen := map[uuid.UUID]bool{}
		for _, e := range best {
			if tries >= heldSearchCap {
				break
			}
			if seen[e.CardID] {
				continue
			}
			seen[e.CardID] = true
			// A permanent the cast sacrifices (ADR 0135 §4) leaves anyway.
			if full, named := excluded[e.CardID]; named && !full {
				continue
			}
			// tap13 (#7222, #7223): a plain source the plan taps is also
			// left out together with every plain candidate the plan leaves
			// untapped, so the chain is funded from the plan's own spare
			// mana or from a costed source. Leaving out the Talisman whose
			// {C} funded Izzet Signet had the planner take the other
			// Talisman's, which scores no better, so Azorius Chancery's
			// spare {U} never funded it (Breya, seed 45016 r4); leaving out
			// the Island that started the chain had it take Hallowed
			// Fountain, the other land Distinguished Conjurer needs, so the
			// chain Sulfurous Springs' {C} starts through Darkwater
			// Catacombs was never reached (Archwing Dragon, seed 45011).
			outs := [][]uuid.UUID{{e.CardID}}
			bigAt := -1
			if !e.Costed {
				if spare := unplannedPlain(best, ordinary, excluded, left); len(spare) > 0 {
					outs = append(outs, append([]uuid.UUID{e.CardID}, spare...))
				}
				// #7446: a big source that floats mana is also left out
				// together with every untapped plain one that makes as
				// much. Leaving out Thran Dynamo alone had the planner
				// fund Izzet Signet from Gaea's Cradle, which floats
				// more, so the Forest that funds it for one mana was
				// never reached (Spitfire Handler's {R}, seed 113201 r11).
				if s, ok := sourceFor(ordinary, e); ok && len(s.Slots) > 1 && costedOvershoots(best, all, cost, xValue) {
					if big := unplannedAsBig(best, ordinary, excluded, left, len(s.Slots)); len(big) > 0 {
						bigAt = len(outs)
						outs = append(outs, append([]uuid.UUID{e.CardID}, big...))
					}
				}
			}
			for i, out := range outs {
				if tries >= heldSearchCap {
					break
				}
				tries++
				ex := make(map[uuid.UUID]bool, len(excluded)+len(left)+len(out))
				for id, full := range excluded {
					ex[id] = full
				}
				for id := range left {
					ex[id] = true
				}
				for _, id := range out {
					ex[id] = true
				}
				alt, ok := g.autoTapCostedLocked(p, cost, xValue, ex, wish)
				if !ok {
					continue
				}
				// tap64 (#8546): an alternative that still makes more than
				// the cost is trimmed to its own permanents first.
				alt = g.trimCostedOwnLocked(p, cost, xValue, excluded, wish, all, score, alt)
				sc, th := score(alt)
				if !th.noDearerThan(firstThrift) || !costedTrimBetter(sc, alt, bestScore, best) {
					continue
				}
				// The big source's try never spends one more Keep source,
				// not even for a held card (#7446).
				if i == bigAt && sc.keep > bestScore.keep {
					continue
				}
				if nextPlan == nil || costedTrimBetter(sc, alt, nextScore, nextPlan) {
					nextPlan, nextScore, nextOut = alt, sc, out
				}
			}
		}
		if nextPlan != nil {
			best, bestScore = nextPlan, nextScore
			for _, id := range nextOut {
				left[id] = true
			}
			improved = true
		}
	}
	if bestScore.payable < len(j.held) || bestScore.keep > 0 {
		best, bestScore = g.swapCostedLocked(p, cost, xValue, excluded, wish, all, score, best, bestScore, firstThrift)
	}
	// tap64 (#8546): last, the plan trimmed to its own permanents, taken
	// when it scores no worse and taps fewer.
	consider(g.trimCostedOwnLocked(p, cost, xValue, excluded, wish, all, score, best), true)
	if samePlan(best, plan) {
		return nil, false
	}
	return best, true
}

// unplannedPlain is the permanents with an ordinary mana ability that
// `plan` does not tap and that are not already left out: the plain
// candidates the costed planner reaches for in a left-out source's place.
// A permanent the cast sacrifices (ADR 0135 §4) is not among them.
func unplannedPlain(plan tapPlan, ordinary []tapSource, excluded, left map[uuid.UUID]bool) []uuid.UUID {
	var out []uuid.UUID
	seen := map[uuid.UUID]bool{}
	for _, s := range ordinary {
		if seen[s.CardID] || left[s.CardID] || plan.hasCard(s.CardID) {
			continue
		}
		seen[s.CardID] = true
		if _, named := excluded[s.CardID]; named {
			continue
		}
		out = append(out, s.CardID)
	}
	return out
}

// unplannedAsBig is unplannedPlain's permanents that make `n` mana or
// more from one ability (#7446).
func unplannedAsBig(plan tapPlan, ordinary []tapSource, excluded, left map[uuid.UUID]bool, n int) []uuid.UUID {
	var big []tapSource
	for _, s := range ordinary {
		if len(s.Slots) >= n {
			big = append(big, s)
		}
	}
	return unplannedPlain(plan, big, excluded, left)
}

// swapCostedLocked is swapHeldLocked's swap step (#6995) for a costed
// plan (tapaudit11). The climb above leaves out a planned permanent, alone
// or with every unplanned plain candidate (tap13), and the costed planner
// then takes what its order meets first among the rest. Neither try names
// the one source that should come in: Nim Shambler {2}{B}{B} was paid with
// Golgari Rot Farm and Golgari Signet funded by Sol Ring, floating Sol
// Ring's other {C}, and neither try reached the plan in which Yavimaya
// Coast's {C} funds the Signet and the four mana are exact (seed 45904,
// round 6). So it tries the plans that tap one
// planned permanent fewer and one named unplanned candidate (every other
// unplanned candidate left out for that solve, the plain candidates asked
// before all of them), and moves to the one `score` ranks highest while it
// beats the plan it climbs from and spends nothing `first` did not.
// Permanents of one name are one choice, and it tries at most
// heldSearchCap plans.
//
// Ordering only, as the climb: the same cost from the same candidates, a
// caller's locks and exclusions kept, the plan carried out on a clone
// first by the caller.
//
// Caller must hold g.mu.
func (g *Game) swapCostedLocked(p *Player, cost ParsedCost, xValue int, excluded map[uuid.UUID]bool, wish *autoTapWish, all []tapSource,
	score func(tapPlan) (heldScore, heldThrift), best tapPlan, bestScore heldScore, first heldThrift) (tapPlan, heldScore) {
	tries := 0
	for improved := true; improved && tries < heldSearchCap; {
		improved = false
		var ins, unplanned []uuid.UUID
		seenIn := map[string]bool{}
		seenID := map[uuid.UUID]bool{}
		for _, s := range all {
			if best.hasCard(s.CardID) || excluded[s.CardID] || seenID[s.CardID] {
				continue
			}
			seenID[s.CardID] = true
			unplanned = append(unplanned, s.CardID)
			if name := g.sourceNameLocked(s.CardID); !seenIn[name] {
				seenIn[name] = true
				ins = append(ins, s.CardID)
			}
		}
		if len(ins) == 0 {
			break
		}
		var outs []uuid.UUID
		seenOut := map[string]bool{}
		for _, e := range best {
			// A permanent the cast sacrifices (ADR 0135 §4) leaves anyway.
			if full, named := excluded[e.CardID]; named && !full {
				continue
			}
			if name := g.sourceNameLocked(e.CardID); !seenOut[name] {
				seenOut[name] = true
				outs = append(outs, e.CardID)
			}
		}
		var next tapPlan
		var nextScore heldScore
		for _, out := range outs {
			outName := g.sourceNameLocked(out)
			for _, in := range ins {
				if tries >= heldSearchCap {
					break
				}
				if g.sourceNameLocked(in) == outName {
					continue
				}
				tries++
				ex := make(map[uuid.UUID]bool, len(excluded)+len(unplanned)+1)
				for id, full := range excluded {
					ex[id] = full
				}
				for _, id := range unplanned {
					if id != in {
						ex[id] = true
					}
				}
				ex[out] = true
				// The plain candidates first: the costed planner's order
				// may book a painland's coloured ability where its {C}
				// starts the same chain. All of them only when the plain
				// ones find no plan.
				alt, ok := g.autoTapCostedKeepingLocked(p, cost, xValue, ex, wish, cheapSource)
				if !ok {
					alt, ok = g.autoTapCostedLocked(p, cost, xValue, ex, wish)
				}
				if !ok || !alt.hasCard(in) {
					continue
				}
				sc, th := score(alt)
				if !th.noDearerThan(first) || !sc.better(bestScore) {
					continue
				}
				if next == nil || sc.better(nextScore) {
					next, nextScore = alt, sc
				}
			}
		}
		if next != nil {
			best, bestScore = next, nextScore
			improved = true
		}
	}
	return best, bestScore
}

// leansOnBigDear reports whether `plan` books a dear source that makes
// more than one mana (a Treasure-like or once-a-turn source with a
// surplus), beside which mana left does not count (#6933, #7033).
func leansOnBigDear(plan tapPlan, sources []tapSource) bool {
	for _, e := range plan {
		if s, ok := sourceFor(sources, e); ok && dearSource(s) && len(s.Slots) > 1 {
			return true
		}
	}
	return false
}

// costedOvershoots is overshoots for a costed plan: the mana its entries
// make, less what the costed ones owe, is more than `cost` asks for.
func costedOvershoots(plan tapPlan, sources []tapSource, cost ParsedCost, xValue int) bool {
	net := 0
	for _, e := range plan {
		s, ok := sourceFor(sources, e)
		if !ok {
			continue
		}
		if dearSource(s) && len(s.Slots) > 1 {
			return false
		}
		net += len(s.Slots) - s.Cost.Generic - len(s.Cost.Required)
	}
	return net > cost.GenericWithX(xValue)+len(cost.Required)
}

// fullerPlanLocked (#6989) is a second look at an ordinary plan, after the held
// cards' hill-climb (keepHeldCardsLocked), for the two plans that
// hill-climb cannot reach because it leaves out one planned permanent at
// a time and keeps a step only when it scores better:
//
//   - every Keep source left out at once. With two utility lands beside
//     plain ones (Inventors' Fair and Rogue's Passage beside seven
//     Islands), leaving out one has the planner tap the other, which
//     scores no better, so the all-Islands plan was never tried (Wurmcoil
//     Engine, seeds 36002 and 36011).
//   - a permanent the plan taps for less than it can make left out. A
//     land enchanted with Weirding Wood ("{T}: Add two mana of any one
//     color.") was tapped for its own {G} as one of three Forests, which
//     neither overshoots nor taps a Keep source, so the hill-climb never
//     ran (Morska, Printlifter Ooze, Bloodroot Apothecary).
//   - a source that overshoots (#6933) left out together with every Keep
//     source. Sol Ring paid Hot Pursuit's {1} and floated a {C} beside a
//     spare Plains, because without Sol Ring the planner kept the Plains
//     for the hand and tapped Tocasia's Dig Site, which scores no better.
//
// It weighs those plans with the held cards' judge and takes one that
// scores better (heldScore: held cards payable, Keep sources tapped, mana
// left) and spends nothing the plan did not (heldThrift). Ordering only,
// under the bounds keepHeldCardsLocked keeps: same cost, same candidates,
// a caller's locks stay excluded, and the payer carries a changed plan
// out on a clone first.
//
// Caller must hold g.mu.
func (g *Game) fullerPlanLocked(controller uuid.UUID, plan tapPlan, short ParsedCost, excluded map[uuid.UUID]bool, wish *autoTapWish) (tapPlan, bool) {
	if len(plan) == 0 {
		return nil, false
	}
	sources := gatherWishedSources(g, controller, excluded, wish)
	most := map[uuid.UUID]int{}
	least := map[uuid.UUID]int{}
	for _, s := range sources {
		if n := len(s.Slots); n > most[s.CardID] {
			most[s.CardID] = n
		}
		if n := len(s.Slots); least[s.CardID] == 0 || n < least[s.CardID] {
			least[s.CardID] = n
		}
	}
	keeps := map[uuid.UUID]bool{}
	for _, s := range sources {
		if s.Keep != keepPlain && !dearSource(s) {
			keeps[s.CardID] = true
		}
	}
	tapsKeep := false
	under := map[uuid.UUID]bool{}
	for _, e := range plan {
		if keeps[e.CardID] {
			tapsKeep = true
		}
		s, ok := sourceFor(sources, e)
		if !ok || dearSource(s) {
			continue
		}
		if full, named := excluded[e.CardID]; named && !full {
			continue // the cast sacrifices it (ADR 0135 §4)
		}
		if len(s.Slots) < most[e.CardID] {
			under[e.CardID] = true
		}
	}
	// tapaudit8 (#7037): a permanent the plan leaves out whose fuller
	// ability makes more than its own (a land enchanted with Weirding
	// Wood). The planner tapped such an Island for its {U} among five
	// lands for {3}{W}{U}, and the held cards' climb then swapped it for
	// Hostile Desert to keep Seal of Cleansing payable, so the plan the
	// neighbour tries below reach (the Island's two, two Islands and a
	// Plains, leaving a Plains and the Desert) was never weighed.
	idle := false
	for _, s := range sources {
		if plan.hasCard(s.CardID) || dearSource(s) || s.Keep != keepPlain || least[s.CardID] >= most[s.CardID] {
			continue
		}
		if _, named := excluded[s.CardID]; named {
			continue
		}
		idle = true
		break
	}
	// A plan that floats part of a big source's mana (Sol Ring for a
	// lone {1}) where leaving that source out has the planner reach for
	// a utility land instead: the source and every Keep source out.
	var bigs []uuid.UUID
	if overshoots(plan, sources, short) {
		seen := map[uuid.UUID]bool{}
		for _, e := range plan {
			if most[e.CardID] > 1 && !seen[e.CardID] {
				if full, named := excluded[e.CardID]; !named || full {
					seen[e.CardID] = true
					bigs = append(bigs, e.CardID)
				}
			}
		}
	}
	// tap12 (#7162): the plan taps one-mana sources while a plain source
	// that makes more stays untapped. With Forsaken Monument out (each
	// {C} makes another), Hedron Archive's {4} took Urza's Mine, a
	// Mountain and the Forest where the Mine and a Talisman pay exactly
	// and leave the Forest for a held {2}{G} (seed 39308). Leaving one
	// basic out had the planner take the other, so every one-mana
	// candidate is left out at once.
	// tap33 (#7846): the idle source that makes more may be a mana
	// creature or a utility rock too. Hedron Archive's {4} took a Kozilek's
	// Channeler, a Mountain and a Forest where both Channelers pay and leave
	// the lands for a held Grizzly Bears. The judge weighs the plan: it taps
	// one more Keep source, so it wins only by leaving more held cards
	// payable, and with nothing held the lands still pay.
	smalls := map[uuid.UUID]bool{}
	tapsSmall, idleBig := false, false
	for _, s := range sources {
		if dearSource(s) {
			continue
		}
		if full, named := excluded[s.CardID]; named && !full {
			continue
		}
		if most[s.CardID] == 1 {
			smalls[s.CardID] = true
			tapsSmall = tapsSmall || plan.hasCard(s.CardID)
		} else if !plan.hasCard(s.CardID) {
			idleBig = true
		}
	}
	if !tapsSmall || !idleBig {
		smalls = nil
	}
	if !tapsKeep && len(under) == 0 && !idle && len(bigs) == 0 && len(smalls) == 0 {
		return nil, false
	}
	j := &heldJudge{g: g, wish: wish, controller: controller, held: wish.heldCards(g, controller), lands: wish.landDropColors(g, controller), base: excluded, paid: &short,
		sources: heldSourceMemo(g, wish)}
	best := plan
	bestScore, firstThrift := j.judge(plan, sources)
	// moreTaps lets the alternative tap more permanents than the plan
	// (heldThrift.taps), for the overshoot tries alone (#7031): a Forest
	// enchanted with Utopia Sprawl and Wild Growth makes three, and for
	// {1}{G} two plain Forests pay in full where it floats one. Such a plan
	// scores better only by leaving more mana to make, which, from the
	// same sources for the same cost, is floating less.
	moreTaps := false
	try := func(out ...map[uuid.UUID]bool) {
		ex := make(map[uuid.UUID]bool, len(excluded)+len(keeps)+len(under))
		for id, full := range excluded {
			ex[id] = full
		}
		for _, o := range out {
			for id := range o {
				if full, named := excluded[id]; named && !full {
					continue
				}
				ex[id] = true
			}
		}
		alt, ok, _ := g.autoTapWishedDearLocked(controller, short, 0, ex, wish)
		if !ok {
			return
		}
		sc, th := j.judge(alt, sources)
		if moreTaps && th.taps > firstThrift.taps {
			// tap120 (#9947): and only by that. A plan of more taps that
			// leaves more held cards payable is #7038's one more tap,
			// bounded by the first plan's taps (oneMoreTapLocked,
			// floatOneMoreLocked); the plan here may already be that one
			// more, so taking it again would tap two more.
			if sc.payable != bestScore.payable || sc.keep > bestScore.keep || sc.left <= bestScore.left {
				return
			}
			th.taps = firstThrift.taps
		}
		if th.noDearerThan(firstThrift) && sc.better(bestScore) {
			best, bestScore = alt, sc
		}
	}
	if tapsKeep {
		try(keeps)
	}
	if len(under) > 0 {
		try(under)
		if tapsKeep {
			try(keeps, under)
		}
	}
	if len(under) > 0 || idle {
		// tapaudit7 (#7029): or the source stays in and a neighbour in the plan is
		// left out, one at a time, so the source pays with its fuller
		// ability. An Island enchanted with Weirding Wood was tapped for
		// its own {U} beside Command Tower and a Plains for {2}{U}: left
		// out, the planner reached for a utility land, which scores no
		// better, but with the Tower (and the utility land) left out the
		// Island's two mana and the Plains pay (Final-Word Phantom, seed
		// 37211).
		//
		// tap19: and with every dear source the plan leaves untapped left
		// out too. With the neighbour out, the greedy recruit cracks a
		// Treasure for the mana still owed before it tries the enchanted
		// land's fuller sibling (#6778's retry runs only when the recruit
		// fails), so the plan scores dearer and is dropped. A Forest
		// enchanted with Gift of Paradise was tapped for its {G} beside
		// Canopy Vista and a Plains for {2}{G}, two Treasures untapped,
		// where its two and the Plains pay (David and Carol Marcus, seed
		// 93101 r6).
		dears := map[uuid.UUID]bool{}
		for _, s := range sources {
			if dearSource(s) && !s.Wanted && !plan.hasCard(s.CardID) {
				if _, named := excluded[s.CardID]; !named {
					dears[s.CardID] = true
				}
			}
		}
		tried := map[uuid.UUID]bool{}
		for _, e := range plan {
			if under[e.CardID] || tried[e.CardID] {
				continue
			}
			tried[e.CardID] = true
			if full, named := excluded[e.CardID]; named && !full {
				continue // the cast sacrifices it (ADR 0135 §4)
			}
			try(map[uuid.UUID]bool{e.CardID: true})
			if len(keeps) > 0 {
				try(keeps, map[uuid.UUID]bool{e.CardID: true})
			}
			if len(dears) > 0 {
				try(dears, map[uuid.UUID]bool{e.CardID: true})
			}
		}
	}
	moreTaps = true
	for _, id := range bigs {
		try(keeps, map[uuid.UUID]bool{id: true})
	}
	// tapaudit19 (#7441): a plan that floats beside a source of more than
	// one mana, where leaving a one-mana land out has the planner reach for
	// its untapped twin. Marhault Elsdragon {5}{R}{R}{G} took two Mountains,
	// two Forests and Bighorner Rancher's five {G}, floating one, where the
	// Mountains, one Forest and the Rancher pay exactly; with one Forest
	// left out the recruit took another Forest (seed 115702 r9). So each
	// planned one-mana source is left out with every untapped source of its
	// name, once per name.
	if len(bigs) > 0 {
		names := map[string]bool{}
		for _, e := range plan {
			if most[e.CardID] != 1 {
				continue
			}
			if full, named := excluded[e.CardID]; named && !full {
				continue
			}
			name := g.sourceNameLocked(e.CardID)
			if names[name] {
				continue
			}
			names[name] = true
			out := map[uuid.UUID]bool{e.CardID: true}
			twins := false
			for _, s := range sources {
				if out[s.CardID] || plan.hasCard(s.CardID) || most[s.CardID] != 1 {
					continue
				}
				if _, named := excluded[s.CardID]; named {
					continue
				}
				if g.sourceNameLocked(s.CardID) == name {
					out[s.CardID] = true
					twins = true
				}
			}
			if twins {
				try(out)
			}
		}
	}
	// tapacts1: a mana trigger doubles a whole kind of source (Nissa, Who
	// Shakes the World: every Forest makes {G}{G}). Leaving one doubled
	// Forest out has the planner take another, or Canopy Vista, a Forest
	// too, so Chitterspitter's {G} floated a {G} where Hinterland Harbor
	// pays exactly (seed 135404). So, once per size, every candidate that
	// makes at least as much as a big source the plan taps is left out,
	// with the Keep sources and without them (the doubled Forest the plan
	// taps may itself be a creature Nissa animated). And Arch of Orazca's {5} took three doubled
	// Forests, floating one and leaving held Ruinous Intrusion {3}{G}
	// unpayable, where one Forest and Incubation Druid's three pay
	// exactly and leave two Forests (seed 135413): with two or more big
	// sources planned, all of them but one are left out.
	sizes := map[int]bool{}
	for _, id := range bigs {
		n := most[id]
		if sizes[n] {
			continue
		}
		sizes[n] = true
		peers := map[uuid.UUID]bool{}
		for _, s := range sources {
			if dearSource(s) || most[s.CardID] < n {
				continue
			}
			if full, named := excluded[s.CardID]; named && !full {
				continue
			}
			peers[s.CardID] = true
		}
		if len(peers) > 1 {
			try(keeps, peers)
			try(peers)
		}
	}
	if len(bigs) > 1 {
		kept := map[string]bool{}
		for _, id := range bigs {
			name := g.sourceNameLocked(id)
			if kept[name] {
				continue
			}
			kept[name] = true
			rest := map[uuid.UUID]bool{}
			for _, other := range bigs {
				if other != id {
					rest[other] = true
				}
			}
			try(rest)
		}
	}
	if len(smalls) > 0 {
		try(smalls)
		// tap33 (#7846): and every one-mana source but those of one name,
		// once per name in candidate order, for a cost the bigger sources
		// pay only with one small one beside them. Reality Smasher's
		// {4}{C} took Battlefield Forge, a Snow-Covered Forest, a Kozilek's
		// Channeler and Shrine of the Forsaken Gods, stranding two held
		// Grizzly Bears, where both Channelers and the Shrine pay; with
		// every one-mana source out the Channelers alone are one short.
		names := map[string]bool{}
		for _, s := range sources {
			if !smalls[s.CardID] {
				continue
			}
			name := g.sourceNameLocked(s.CardID)
			if names[name] {
				continue
			}
			names[name] = true
			rest := map[uuid.UUID]bool{}
			for id := range smalls {
				if g.sourceNameLocked(id) != name {
					rest[id] = true
				}
			}
			if len(rest) > 0 {
				try(rest)
			}
		}
	}
	if samePlan(best, plan) {
		return nil, false
	}
	return best, true
}

// fewerDearPlainLocked is #6779's retry without a Signet (tapaudit8).
// #6779 asks the costed planner for a plan with no dear candidate, and the
// costed planner finds none on a board with no source whose ability costs
// mana, so a plan of plain sources that spends nothing dear was never
// tried. The coloured pass is first-found: with Vault of Champions ({W} or
// {B}), Spectator Seating ({R} or {W}), a Mountain and a Treasure, it booked
// the Vault for Anguished Unmaking's {W}, and the Treasure was the only
// {B} left, so the Treasure was cracked where the Seating's {W} and the
// Vault's {B} pay (seed 38704 r4).
//
// It solves once more from the same candidates less the dear ones
// (dearSource), keeping a dear candidate the spell asks for (Wanted: a
// Treasure for Hired Hexblade), and takes the plan when it spends strictly
// fewer dear candidates than `plan`. A plan may tap more permanents, the
// trade #6779 already makes.
//
// ORDERING ONLY, under #6779's bounds: the same cost from the same
// candidates, the caller's locks and exclusions stay excluded, the
// affordability probe skips it, and the payer carries the plan out on a
// clone first (planFundsLocked).
//
// Caller must hold g.mu.
func (g *Game) fewerDearPlainLocked(controller uuid.UUID, plan tapPlan, short ParsedCost, excluded map[uuid.UUID]bool, wish *autoTapWish) (tapPlan, bool) {
	all := gatherWishedSources(g, controller, excluded, wish)
	cheap := make([]tapSource, 0, len(all))
	for _, s := range all {
		if dearSource(s) && !s.Wanted {
			continue
		}
		cheap = append(cheap, s)
	}
	if len(cheap) == len(all) {
		return nil, false
	}
	sortTapSources(cheap)
	alt, ok := g.solveTapPlanLocked(controller, cheap, short, 0, wish)
	if !ok || dearCount(alt, all) >= dearCount(plan, all) {
		return nil, false
	}
	return alt, true
}

// plainKeepingLocked is #6834's retry without a costed ability
// (tapaudit10, #7189). #6834 asks the costed planner for a plan over the plain
// candidates (plainSource: nothing dear, no Keep rank), and that planner
// books at least one costed ability in every plan it finds. Where the only
// costed sources are filter lands (Surveillance Room: {1}, {T}: one mana of
// any colour), it funds a filter from one more land and taps a permanent
// the plain candidates did not need: SP//dr {3}{W}{U} paid two Islands, a
// Plains, Abandoned Campground and two Rooms, one filtering the
// Campground's mana, where the Islands, the Plains and the Rooms' {C} pay
// (seed 42322, turn 7).
//
// It solves `short` once more from the plain candidates alone. The caller
// keeps the plan when it taps no more permanents than the costed one.
// ORDERING ONLY, under #6834's bounds: the same cost from a subset of the
// same candidates, the caller's locks and exclusions stay excluded, the
// affordability probe skips it, and the payer carries the plan out on a
// clone first (planFundsLocked).
//
// Caller must hold g.mu.
func (g *Game) plainKeepingLocked(controller uuid.UUID, short ParsedCost, excluded map[uuid.UUID]bool, wish *autoTapWish) (tapPlan, bool) {
	plain := keepSources(gatherWishedSources(g, controller, excluded, wish), plainSource)
	if len(plain) == 0 {
		return nil, false
	}
	sortTapSources(plain)
	return g.solveTapPlanLocked(controller, plain, short, 0, wish)
}

// plannedPermanents is how many permanents `plan` taps or spends: its
// distinct cards, the floating pool left out.
func plannedPermanents(plan tapPlan) int {
	seen := make(map[uuid.UUID]bool, len(plan))
	for _, e := range plan {
		if e.CardID != uuid.Nil {
			seen[e.CardID] = true
		}
	}
	return len(seen)
}

// dearCount is how many of `plan`'s entries book a dear candidate.
func dearCount(plan tapPlan, sources []tapSource) int {
	n := 0
	for _, e := range plan {
		if s, ok := sourceFor(sources, e); ok && dearSource(s) {
			n++
		}
	}
	return n
}

// lessDearCostedLocked is #6779's retry for a plan that must spend
// something dear (tapaudit7, #7030). #6779 asks the costed planner for a plan with
// no dear candidate at all, so when one is unavoidable (only City of Brass
// or a Treasure makes the {U}) a Signet that spares a SECOND was never
// tried: Cyclonic Rift cracked a Treasure beside City of Brass where an
// Orzhov Signet funded by a Plains paid in its place, and The Ur-Dragon
// paid Mana Confluence's life beside City of Brass where a Dimir Signet
// did.
//
// It asks the costed planner once per dear permanent the plan spends, with
// that permanent left out and every other candidate allowed (and, from the
// second round on, the ones earlier rounds left out; #7160), and weighs the
// plans that spend strictly fewer dear candidates and no more of
// anything else dear (life, energy, frozen sources, riders; heldThrift),
// leaving at least as many held cards payable; of those it takes the one
// with the fewest sacrifices (tapSource.lastResort), then the fewest dear
// candidates, then the least life. A plan may tap more
// permanents: a Signet and the land that funds it are two taps where a
// Treasure is one, the trade #6779 already makes.
//
// ORDERING ONLY, under #6779's bounds: the same cost from the same
// candidates, the caller's locks and exclusions stay excluded, the
// affordability probe skips it, and the payer carries the plan out on a
// clone first (planFundsLocked).
//
// Caller must hold g.mu.
func (g *Game) lessDearCostedLocked(p *Player, plan tapPlan, cost ParsedCost, xValue int, excluded map[uuid.UUID]bool, wish *autoTapWish) (tapPlan, bool) {
	if p == nil || len(plan) == 0 || g.producesManaReplacementsExistLocked() {
		return nil, false
	}
	costed := netPositiveCosted(gatherSources(g, p.ID, excluded, wish.withoutRestricted(), true))
	if len(costed) == 0 {
		return nil, false
	}
	ordinary := gatherWishedSources(g, p.ID, excluded, wish)
	all := append(append([]tapSource(nil), ordinary...), costed...)
	j := &heldJudge{g: g, wish: wish, controller: p.ID, held: wish.heldCards(g, p.ID), lands: wish.landDropColors(g, p.ID), base: excluded, paid: paidWithX(cost, xValue)}
	firstScore, first := j.judge(plan, all)
	if first.dear < 2 {
		// One dear candidate is all #6779's retry could not spare.
		return nil, false
	}
	// lastResorts counts the sacrifices and the like a plan spends
	// (tapSource.lastResort): of two plans that each spare one dear
	// candidate, the one that keeps the Treasure is taken, the planner's
	// own tier order (a sacrifice is reached for after life).
	lastResorts := func(c tapPlan) int {
		n := 0
		for _, e := range c {
			if s, ok := sourceFor(all, e); ok && s.lastResort() {
				n++
			}
		}
		return n
	}
	// tapaudit9 (#7160): each round leaves out one more of the current plan's
	// dear permanents, keeping those an earlier round left out, so a plan
	// that needs two of the first plan's dear sources out (a Treasure
	// funding a second Signet in Mana Confluence's place, the other
	// Treasure kept) is reached. Each round must spend strictly fewer dear
	// candidates, so there are at most first.dear rounds.
	var taken tapPlan
	cur, curScore, curThrift, curEx := plan, firstScore, first, excluded
	for curThrift.dear >= 2 {
		var best tapPlan
		var bestThrift heldThrift
		var bestScore heldScore
		var bestEx map[uuid.UUID]bool
		bestLast := 0
		tried := map[uuid.UUID]bool{}
		for _, e := range cur {
			s, ok := sourceFor(all, e)
			if !ok || !dearSource(s) || tried[e.CardID] {
				continue
			}
			tried[e.CardID] = true
			if full, named := excluded[e.CardID]; named && !full {
				continue // the cast sacrifices it (ADR 0135 §4)
			}
			// tap14 (#7238): the dear permanent is also left out together
			// with every dear candidate the plan leaves untapped, so the
			// costed planner funds the chain from the plan's own sources.
			// With four Treasures out, leaving out Mana Confluence had the
			// planner crack another Treasure for Darkwater Catacombs' {1}
			// rather than chain the Catacombs' {U} into Dimir Signet, which
			// spends no more dear candidates (Consult the Necrosages, seed
			// 47402 r11); City of Brass and Sungrass Prairie beside three
			// Treasures likewise (Atraxa, seed 45909 r17).
			outs := [][]uuid.UUID{{e.CardID}}
			if spare := unplannedDear(cur, all, curEx); len(spare) > 0 {
				outs = append(outs, append([]uuid.UUID{e.CardID}, spare...))
			}
			for _, out := range outs {
				ex := make(map[uuid.UUID]bool, len(curEx)+len(out))
				for id, full := range curEx {
					ex[id] = full
				}
				for _, id := range out {
					ex[id] = true
				}
				alt, ok := g.autoTapCostedKeepingLocked(p, cost, xValue, ex, wish, nil)
				if !ok {
					continue
				}
				sc, th := j.judge(alt, all)
				if !(th.dear < curThrift.dear && th.pain <= curThrift.pain && th.energy <= curThrift.energy &&
					th.frozen <= curThrift.frozen && th.wanted >= curThrift.wanted && th.reads >= curThrift.reads &&
					th.rider <= curThrift.rider && sc.payable >= curScore.payable) {
					continue
				}
				last := lastResorts(alt)
				if best == nil || last < bestLast || (last == bestLast && (th.dear < bestThrift.dear || (th.dear == bestThrift.dear && th.pain < bestThrift.pain))) {
					best, bestThrift, bestScore, bestLast, bestEx = alt, th, sc, last, ex
				}
			}
		}
		if best == nil || bestLast > lastResorts(cur) {
			break
		}
		taken, cur, curScore, curThrift, curEx = best, best, bestScore, bestThrift, bestEx
	}
	if taken == nil {
		return nil, false
	}
	return taken, true
}

// unplannedDear is the permanents `plan` does not tap whose every
// candidate is dear (dearSource: a Treasure, City of Brass, Mana
// Confluence), and that are not already left out. A painland, whose {C}
// costs nothing, is not among them, nor is a permanent the cast
// sacrifices (ADR 0135 §4).
func unplannedDear(plan tapPlan, sources []tapSource, excluded map[uuid.UUID]bool) []uuid.UUID {
	cheap := map[uuid.UUID]bool{}
	for _, s := range sources {
		if !dearSource(s) {
			cheap[s.CardID] = true
		}
	}
	var out []uuid.UUID
	seen := map[uuid.UUID]bool{}
	for _, s := range sources {
		if seen[s.CardID] || cheap[s.CardID] || plan.hasCard(s.CardID) {
			continue
		}
		seen[s.CardID] = true
		if _, named := excluded[s.CardID]; named {
			continue
		}
		out = append(out, s.CardID)
	}
	return out
}

// lessDearFallbackLocked is #6779's and #7030's retries for the costed
// fallback's plan (tap11, #7143). They ran only after an ordinary plan,
// so when no ordinary plan paid and the costed planner's shortest chain
// leaned on a Treasure, a longer chain that paid without it was never
// asked for: Teval, Arbiter of Virtue cracked a Treasure beside an
// untapped Dimir Signet that the Boros Signet's spare mana funded. And
// betterCostedLocked cannot take that chain, because a Signet tapped
// is a Keep source where the Treasure is not (heldScore.keep).
//
// When `plan` spends a dear candidate, it asks the costed planner with
// every dear candidate left out (cheapSource, #6779) and, when that
// finds nothing and the plan spends two, lessDearCostedLocked's one
// left out at a time. A plan with no dear candidate is taken only when
// it spends nothing else dear the first did not (heldThrift, taps aside:
// a Signet and its funding are two taps where a Treasure is one, the
// trade #6779 already makes) and leaves as many held cards payable.
//
// ORDERING ONLY, under #6779's bounds: the same cost from the same
// candidates, the caller's locks and exclusions stay excluded, the
// affordability probe skips it, and the payer carries the plan out on a
// clone first (planFundsLocked).
//
// Caller must hold g.mu.
func (g *Game) lessDearFallbackLocked(p *Player, plan tapPlan, cost ParsedCost, xValue int, excluded map[uuid.UUID]bool, wish *autoTapWish) (tapPlan, bool) {
	if p == nil || len(plan) == 0 || g.producesManaReplacementsExistLocked() {
		return nil, false
	}
	costed := netPositiveCosted(gatherSources(g, p.ID, excluded, wish.withoutRestricted(), true))
	ordinary := gatherWishedSources(g, p.ID, excluded, wish)
	all := append(append([]tapSource(nil), ordinary...), costed...)
	if dearCount(plan, all) == 0 {
		return nil, false
	}
	j := &heldJudge{g: g, wish: wish, controller: p.ID, held: wish.heldCards(g, p.ID), lands: wish.landDropColors(g, p.ID), base: excluded, paid: paidWithX(cost, xValue)}
	firstScore, first := j.judge(plan, all)
	if cplan, ok := g.autoTapCostedKeepingLocked(p, cost, xValue, excluded, wish, cheapSource); ok {
		sc, th := j.judge(cplan, all)
		if th.dear < first.dear && th.pain <= first.pain && th.energy <= first.energy &&
			th.frozen <= first.frozen && th.wanted >= first.wanted && th.reads >= first.reads &&
			th.rider <= first.rider && sc.payable >= firstScore.payable {
			return cplan, true
		}
	}
	return g.lessDearCostedLocked(p, plan, cost, xValue, excluded, wish)
}

// unplannedCostedBeside reports whether `plan` funds a costed source
// (a Signet, a filter land) while another net-positive costed source is
// left untapped (#7248). That source, funded inside the plan, may pay in
// a plain source's place and leave the plain source's mana to make:
// Snow Hound {2}{W} funded Skycloud Expanse from Adarkar Wastes beside an
// untapped Azorius Signet, which Talisman of Progress's {C} funds and
// whose {U} funds the Expanse (seed 49406 r19).
func unplannedCostedBeside(plan tapPlan, costed []tapSource, excluded map[uuid.UUID]bool) bool {
	funds := false
	for _, e := range plan {
		funds = funds || e.Costed
	}
	if !funds {
		return false
	}
	for _, s := range costed {
		if s.Doomed || plan.hasCard(s.CardID) {
			continue
		}
		if _, named := excluded[s.CardID]; named {
			continue
		}
		if len(s.Slots) > s.Cost.Generic+len(s.Cost.Required) {
			return true
		}
	}
	return false
}

// coloursLeftAfter is how many of the five colours the plain sources
// `plan` leaves untapped can make between them for a tap alone (follow4,
// #7248). A permanent the plan taps, or one the cast sacrifices, makes
// none, and a dear candidate (a painland's coloured half, City of Brass,
// a Treasure: dearSource) counts for nothing, so a painland left beside a
// basic is worth its {C} only (Archwing Dragon, #7222).
//
// tap68 (#8559): a colour outside the payer's commander identity counts
// for nothing, as in the generic order (stampOffIdentity).
func coloursLeftAfter(plan tapPlan, ordinary []tapSource) int {
	var had [5]bool
	var off uint8
	for _, s := range ordinary {
		off |= s.OffIdentity
		if s.Doomed || dearSource(s) || plan.hasCard(s.CardID) {
			continue
		}
		for _, slot := range s.Slots {
			for _, opt := range slot.Options {
				if k := strings.Index("WUBRG", opt); k >= 0 && len(opt) == 1 {
					had[k] = true
				}
			}
		}
	}
	return genericColourCount(had, off)
}
