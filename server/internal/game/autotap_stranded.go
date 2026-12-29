package game

import (
	"sort"

	"github.com/google/uuid"
)

// autotap_stranded.go — #6931: a payment that strands a Signet.
//
// The costed planner (#2455) runs when the ordinary one finds no plan,
// and since #6779 and #6834 when the ordinary plan spends a Treasure or
// taps a utility source. When lands alone pay, a Signet is never
// considered. That is right while a land is left to pay the Signet's {1}
// later, but a payment that taps every land and leaves the Signet
// untapped strands it: nothing is left to activate it with, so its mana
// is lost for the turn. Harsh Mentor {1}{R} was paid with Smoldering
// Marsh and a Swamp beside Rakdos Signet; a player paying by hand taps
// the Swamp into the Signet, pays with its {B}{R} and keeps the Marsh.
// The same holds for a Signet the cast sacrifices (Deadly Dispute): it
// leaves anyway, so a land that funds it on its way out is a land saved.
//
// So when the ordinary plan leaves a costed source it could fund no
// longer (its cost is more than the mana the plan leaves, or the cast
// sacrifices it), the costed planner is asked over the plain candidates
// (plainSource: no Treasure, life, card or utility source), and its plan
// is taken when it leaves more mana to make (manaLeftAfter), keeps as
// many held cards payable, taps no more utility sources, and spends
// nothing the first plan did not (heldThrift).
//
// ORDERING ONLY, the bound every planner preference has (#1212): both
// plans pay the same cost from the same candidates, a caller's locks
// stay excluded, and the payer still runs the chosen plan on a clone
// first (planFundsLocked).

// manaLeftAfter is how much mana the sources `plan` leaves untapped
// could still make, by count and not by colour: each permanent's largest
// ordinary output, and each costed source's net gain (what it makes less
// what it owes) when the ordinary mana left could pay the cheapest
// costed source's cost. A permanent the cast sacrifices makes nothing
// afterwards.
//
// tap17 (#7325): a candidate whose mana carries a spend restriction
// (Ancient Ziggurat's creature-only mana, admitted for a creature spell)
// is not mana left: it pays only for some spells, so a plan that leaves
// it untapped and taps a Forest leaves less than one that taps it and
// leaves the Forest. manaLeftRestricted counts it, as a tie-break only.
func manaLeftAfter(plan tapPlan, ordinary, costed []tapSource) int {
	left, _ := manaLeftSplit(plan, ordinary, costed)
	return left
}

// manaLeftRestricted is what the restricted candidates `plan` leaves
// untapped could add beyond manaLeftAfter's count.
func manaLeftRestricted(plan tapPlan, ordinary []tapSource) int {
	_, extra := manaLeftSplit(plan, ordinary, nil)
	return extra
}

// manaLeftSplit is manaLeftAfter's count, and the restricted extra.
func manaLeftSplit(plan tapPlan, ordinary, costed []tapSource) (int, int) {
	in := make(map[uuid.UUID]bool, len(plan))
	for _, e := range plan {
		in[e.CardID] = true
	}
	// tap17 (#7326): a permanent the plan only taps keeps its tapless
	// rows (a Ramos artifact's sacrifice).
	tapOnly := tapOnlyPlanned(plan, ordinary)
	most := map[uuid.UUID]int{}
	mostAny := map[uuid.UUID]int{}
	for _, s := range ordinary {
		if s.Doomed || (in[s.CardID] && !(tapOnly[s.CardID] && !s.Taps)) {
			continue
		}
		n := len(s.Slots)
		if n > mostAny[s.CardID] {
			mostAny[s.CardID] = n
		}
		if s.Restricted {
			continue
		}
		if n > most[s.CardID] {
			most[s.CardID] = n
		}
	}
	// #7326: a permanent whose tap and sacrifice both pay is worth both.
	left, extra := pairedManaLeft(in, ordinary), 0
	for _, n := range most {
		left += n
	}
	for id, n := range mostAny {
		extra += n - most[id]
	}
	type gain struct{ owe, net int }
	gains := map[uuid.UUID]gain{}
	for _, s := range costed {
		if in[s.CardID] || s.Doomed {
			continue
		}
		if _, ordinaryToo := mostAny[s.CardID]; ordinaryToo {
			continue
		}
		owe := s.Cost.Generic + len(s.Cost.Required)
		if !colourFundable(s, in, ordinary, costed) {
			continue
		}
		g := gain{owe: owe, net: len(s.Slots) - owe}
		if old, seen := gains[s.CardID]; !seen || g.net > old.net {
			gains[s.CardID] = g
		}
	}
	if len(gains) == 0 {
		return left, extra
	}
	list := make([]gain, 0, len(gains))
	for _, g := range gains {
		list = append(list, g)
	}
	sort.Slice(list, func(a, b int) bool { return list[a].owe < list[b].owe })
	if left < list[0].owe {
		return left, extra
	}
	for _, g := range list {
		left += g.net
	}
	return left, extra
}

// strandsCosted reports whether `plan` leaves a costed source it can no
// longer fund: one the cast sacrifices, or one whose cost is more than
// the ordinary mana the plan leaves.
func strandsCosted(plan tapPlan, ordinary, costed []tapSource) bool {
	in := make(map[uuid.UUID]bool, len(plan))
	for _, e := range plan {
		in[e.CardID] = true
	}
	left := manaLeftAfter(plan, ordinary, nil)
	for _, s := range costed {
		if in[s.CardID] {
			continue
		}
		if s.Doomed || left < s.Cost.Generic+len(s.Cost.Required) || !colourFundable(s, in, ordinary, costed) {
			return true
		}
	}
	return false
}

// unstrandCostedLocked is the check above: `plan` pays `cost` (through
// the pool shortfall it was planned for), and the result is a costed
// plan for the whole of `cost` that funds the stranded source, or false
// when there is none or it is no better.
//
// #6953: it also runs when `plan` leaves a held card unpayable (the
// held-card check, #6857, tries only the ordinary planner's plans), and
// then a costed plan is taken when it leaves more held cards payable.
// The costed planner's first plan funds the Signet from whichever land
// its order meets first, so the plans with one more of its ordinary
// sources left out are tried too, at most heldSearchCap of them.
//
// #7609: `firstTaps` is how many permanents the planner's first plan
// tapped, before any check changed it. A costed plan that leaves more
// held cards payable may tap one more than that (#7038, the owner's
// decision of 2026-12-22), as oneMoreTapLocked allows a plain plan.
//
// Caller must hold g.mu.
func (g *Game) unstrandCostedLocked(p *Player, plan tapPlan, firstTaps int, short, cost ParsedCost, xValue int, excluded map[uuid.UUID]bool, wish *autoTapWish) (tapPlan, bool) {
	if p == nil || len(plan) == 0 || g.producesManaReplacementsExistLocked() {
		return nil, false
	}
	costed := netPositiveCosted(gatherSources(g, p.ID, excluded, wish.withoutRestricted(), true))
	if len(costed) == 0 {
		return nil, false
	}
	ordinary := gatherWishedSources(g, p.ID, excluded, wish)
	j := &heldJudge{g: g, wish: wish, controller: p.ID, held: wish.heldCards(g, p.ID), lands: wish.landDropColors(g, p.ID), base: excluded, paid: paidWithX(cost, xValue),
		sources: heldSourceMemo(g, wish)}
	all := append(append([]tapSource(nil), ordinary...), costed...)
	stranded := strandsCosted(plan, ordinary, costed)
	// tapaudit12: and when the plan floats mana (overshoots, #6933) beside
	// a costed source it leaves untapped. Silent Submersible {U}{U} took
	// Simic Growth Chamber's {G}{U} and Watery Grave's {U}, floating the
	// {G}, where the Grave funds Sunken Ruins exactly and the Chamber
	// stays (seed 64501 r6). The plain plans keepHeldCardsLocked and
	// fullerPlanLocked weigh for an overshoot never fund the filter land.
	over := overshoots(plan, ordinary, short)
	was, wasThrift := j.judge(plan, all)
	if !stranded && !over && was.payable == len(j.held) {
		return nil, false
	}
	wasLeft := manaLeftAfter(plan, ordinary, costed)
	var best tapPlan
	var bestScore heldScore
	bestLeft := 0
	// #7609: the best plan that needs one tap more than the strict
	// count allows, kept apart so it never replaces a search the plans
	// without the extra tap still get.
	var oneMore tapPlan
	oneMorePayable, oneMoreLeft := 0, 0
	consider := func(c tapPlan) {
		now, nowThrift := j.judge(c, all)
		left := manaLeftAfter(c, ordinary, costed)
		// tap20 (#7446): for an overshoot, the alternative may tap more
		// permanents, as fullerPlanLocked's overshoot tries may (#7031),
		// when it leaves more mana to make: from the same sources for the
		// same cost, that is floating less. Thran Dynamo paid Accursed
		// Duneyard's {2} alone and floated a {C} where an Island funds
		// Izzet Signet exactly (seed 113201 r10).
		if over && nowThrift.taps > wasThrift.taps && left > wasLeft {
			nowThrift.taps = wasThrift.taps
		}
		// #7609: and one tap more than the first plan for a held card.
		// Two Izzet Boilerworks paid {3}{U} and stranded two Izzet Signets
		// beside a held {1}{R}; one Boilerworks funds both Signets, and
		// the other pays for the held card. A Signet and what funds it are
		// two taps where a bounce land is one, so the strict count refused
		// every plan of that shape.
		if nowThrift.taps > wasThrift.taps && now.payable > was.payable && plannedPermanents(c) <= firstTaps+1 {
			nowThrift.taps = wasThrift.taps
			if now.keep <= was.keep && nowThrift.noDearerThan(wasThrift) &&
				(oneMore == nil || now.payable > oneMorePayable || (now.payable == oneMorePayable && left > oneMoreLeft)) {
				oneMore, oneMorePayable, oneMoreLeft = c, now.payable, left
			}
			return
		}
		if now.payable < was.payable || now.keep > was.keep || !nowThrift.noDearerThan(wasThrift) {
			return
		}
		// tap83 (#9188): nor one that leaves fewer held cards payable
		// with the mana the plan floats (#7905, floatAfter), as tap32's
		// keepRetryKeepsHeldLocked refuses. Dimir Aqueduct and a Plains
		// paid {1}{U} and floated the {B} a held card needs; the
		// Aqueduct's {B} into Mossfire Valley strands no filter land and
		// leaves the Plains, more mana, but floats a {G} and strands the
		// held {B}.
		if was.heldAboveKeep(now) {
			return
		}
		if now.payable == was.payable && left <= wasLeft {
			return
		}
		if best == nil || now.payable > bestScore.payable || (now.payable == bestScore.payable && left > bestLeft) {
			best, bestScore, bestLeft = c, now, left
		}
	}
	filter := plainSource
	cplan, ok := g.autoTapCostedKeepingLocked(p, cost, xValue, excluded, wish, filter)
	if !ok && (wasThrift.dear > 0 || was.keep > 0) {
		// tapaudit8 (#7039): the first plan already spends something dear
		// or a utility source, so no plan from the plain candidates alone
		// may exist: Salvation Colossus {6}{W}{W} needs Talisman of
		// Progress's {W} (1 damage) beside the one Plains, and the Izzet
		// Signet the fourth Island could fund was never weighed. Every
		// candidate is allowed then; consider still takes a plan only when
		// it spends nothing the first did not (heldThrift) and taps no more
		// utility sources.
		filter = nil
		cplan, ok = g.autoTapCostedKeepingLocked(p, cost, xValue, excluded, wish, filter)
	}
	if !ok {
		return nil, false
	}
	consider(cplan)
	// #6995: when the first plan strands the Signet, the costed plan's own
	// funding may spend the land a held card needs (seed 36718: Orzhov
	// Signet funded by the Plains Doomed Traveler wants, a Swamp beside
	// it), so the alternatives are tried then too while a held card is
	// left unpayable.
	// tap13 (#7230): and when the costed plan floats mana. Its funding is
	// the planner's first find, unweighed: Faerie Trickery {1}{U}{U}
	// strands Orzhov and Golgari Signet and Darkwater Catacombs on the
	// Island, Watery Grave and Sol Ring, and the costed plan funded a
	// Signet from Sol Ring's spare {C} and floated more, which leaves no
	// more mana, so the first plan stood. With Sol Ring left out, the
	// Island funds the Catacombs and nothing floats (seed 45702 r6).
	//
	// tapaudit12: the costed plan's overshoot is measured against `short`,
	// what the floating pool leaves to pay. Fame {1}{R} from the graveyard
	// with an {R} floating was paid with the pool and a Swamp beside an
	// untapped Rakdos Signet; the costed plan funded the Signet from the
	// Swamp and floated a mana, which against the whole cost read as exact,
	// so the plan with the Swamp left out (the pool's {R} funds the Signet)
	// was never tried (seed 64407 r7).
	//
	// tap21: and when the costed plan itself leaves a costed source whose
	// coloured pip no source left can make (colourFundable). Sarkhan the
	// Mad's costed plan funded Dimir Signet from one Island and spent the
	// other, so the Swamp was left beside Apprentice Wizard's {U}; with
	// an Island left out, the Swamp pays and the Island stays (seed
	// 7520705 r6).
	cnow, _ := j.judge(cplan, all)
	if (!stranded && was.payable < len(j.held)) || ((stranded || over) && (cnow.payable < len(j.held) || costedOvershoots(cplan, all, short, 0) || strandsCosted(cplan, ordinary, costed))) {
		// tap10 (#7108): only an entry that books a costed ability is
		// skipped. A filter land (Rugged Prairie) has a costed ability and
		// a plain one, and tapped for its {C} it is an ordinary source
		// like any other, which a held card may want left (Glaring
		// Fleshraker's {C}, seed 114417).
		type abilityKey struct {
			card uuid.UUID
			ref  string
		}
		isCosted := make(map[abilityKey]bool, len(costed))
		for _, s := range costed {
			isCosted[abilityKey{s.CardID, s.Ref}] = true
		}
		// tap21 (#7247): the costed plan's filter is the planner's first
		// find as well. Bishop of Rebirth {3}{W}{W} funded Sunscorched
		// Divide ({R}{W}) from the Mountain and left Mossfire Valley
		// ({R}{G}) beside Fellwar Stone and Temple Garden: a {W} short of
		// a held Dauntless Veteran {1}{W}{W}. With the Divide left out,
		// the Forest funds Mossfire, and the Mountain is left to fund the
		// Divide for the Veteran (seed 7520200 r17). Tried only while a
		// held card is left unpayable.
		if cnow.payable < len(j.held) {
			for _, alt := range g.otherCostedPlansLocked(p, cplan, costed, cost, xValue, excluded, wish, filter) {
				consider(alt)
			}
			// tap21: and a plain entry with an untapped twin is left out
			// with its twins, or the planner books the twin in its place.
			// Star Compass {2} was paid with two Islands beside Cinder
			// Glade and Ferrous Lake ({1}: {U}{R}); the costed plan funded
			// the Lake from an Island, and with that Island left out it
			// took the other. With both left out, the Glade funds the Lake
			// and the Islands stay for a held Illusionary Terrain {U}{U}
			// (seed 7523302 r6, #7493).
			for _, alt := range g.twinsOutCostedPlansLocked(p, cplan, ordinary, costed, cost, xValue, excluded, wish, filter) {
				consider(alt)
			}
		}
		tries := 0
		for _, e := range cplan {
			if isCosted[abilityKey{e.CardID, e.Ref}] || tries >= heldSearchCap {
				continue
			}
			if full, named := excluded[e.CardID]; named && !full {
				continue
			}
			tries++
			ex := make(map[uuid.UUID]bool, len(excluded)+1)
			for id, full := range excluded {
				ex[id] = full
			}
			ex[e.CardID] = true
			if alt, aok := g.autoTapCostedKeepingLocked(p, cost, xValue, ex, wish, filter); aok {
				consider(alt)
			}
		}
		// tapaudit18 (#7423): the first plan taps a frozen source (Mana
		// Vault, Basalt Monolith: the untap step will not untap it, #1242),
		// so tapping it is already conceded. The costed planner still ranks
		// it last and books every plain source before it, so its plan taps
		// the lands as well and overshoots; leaving those lands out one at a
		// time still taps the other. Frost Raptor {2}{U} was paid with Mana
		// Vault and a Snow-Covered Island, floating a {C}, beside Arcum's
		// Astrolabe, which the Vault's spare {C} funds: Vault and Astrolabe
		// pay alone and the Island and Highland Weald stay untapped (seed
		// 103306 r3). So one more solve leaves out every plain entry of the
		// costed plan but the frozen ones the first plan taps; consider
		// weighs it as it weighs the one-out plans.
		if conceded := frozenTapped(plan, ordinary); len(conceded) > 0 {
			ex := make(map[uuid.UUID]bool, len(excluded)+len(cplan))
			for id, full := range excluded {
				ex[id] = full
			}
			out := 0
			for _, e := range cplan {
				if isCosted[abilityKey{e.CardID, e.Ref}] || conceded[e.CardID] {
					continue
				}
				if full, named := excluded[e.CardID]; named && !full {
					continue
				}
				ex[e.CardID] = true
				out++
			}
			if out > 1 {
				if alt, aok := g.autoTapCostedKeepingLocked(p, cost, xValue, ex, wish, filter); aok {
					consider(alt)
				}
			}
		}
	}
	// #7247: every alternative above changes the costed plan in one place.
	// While the best of them still leaves a held card unpayable, ask with
	// one held card's own payment set aside (autotap_stranded_reserve.go).
	for _, second := range []bool{false, true} {
		cur, payable := plan, was.payable
		if best != nil {
			cur, payable = best, bestScore.payable
		}
		if payable == len(j.held) {
			break
		}
		for _, alt := range g.reservedCostedPlansLocked(p, j, cur, cost, xValue, excluded, wish, all, filter, second) {
			consider(alt)
		}
		if best != nil && bestScore.payable > payable {
			break
		}
	}
	// #7609: the extra tap is taken only for a held card no plan without it
	// keeps payable.
	if oneMore != nil && (best == nil || oneMorePayable > bestScore.payable) {
		return oneMore, true
	}
	return best, best != nil
}

// frozenTapped is the set of permanents `plan` taps whose candidate is
// frozen (#1242: the untap step would not untap it).
func frozenTapped(plan tapPlan, ordinary []tapSource) map[uuid.UUID]bool {
	var out map[uuid.UUID]bool
	for _, e := range plan {
		if s, ok := sourceFor(ordinary, e); ok && s.Frozen {
			if out == nil {
				out = map[uuid.UUID]bool{}
			}
			out[e.CardID] = true
		}
	}
	return out
}
