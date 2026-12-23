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
	left, extra := 0, 0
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
		if s.Doomed || left < s.Cost.Generic+len(s.Cost.Required) {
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
// Caller must hold g.mu.
func (g *Game) unstrandCostedLocked(p *Player, plan tapPlan, short, cost ParsedCost, xValue int, excluded map[uuid.UUID]bool, wish *autoTapWish) (tapPlan, bool) {
	if p == nil || len(plan) == 0 || g.producesManaReplacementsExistLocked() {
		return nil, false
	}
	costed := netPositiveCosted(gatherSources(g, p.ID, excluded, wish.withoutRestricted(), true))
	if len(costed) == 0 {
		return nil, false
	}
	ordinary := gatherWishedSources(g, p.ID, excluded, wish)
	j := &heldJudge{g: g, wish: wish, controller: p.ID, held: heldCardsFor(g, p.ID, wish.paidCard()), lands: landDropColors(g, p.ID), base: excluded,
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
	actsDebug("UNSTRAND plan=%v stranded=%v over=%v was=%+v thrift=%+v held=%d", g.actsPlanNames(plan), stranded, over, was, wasThrift, len(j.held))
	if !stranded && !over && was.payable == len(j.held) {
		return nil, false
	}
	wasLeft := manaLeftAfter(plan, ordinary, costed)
	var best tapPlan
	var bestScore heldScore
	bestLeft := 0
	consider := func(c tapPlan) {
		now, nowThrift := j.judge(c, all)
		left := manaLeftAfter(c, ordinary, costed)
		actsDebug("  CONSIDER %v now=%+v thrift=%+v left=%d wasLeft=%d", g.actsPlanNames(c), now, nowThrift, left, wasLeft)
		if now.payable < was.payable || now.keep > was.keep || !nowThrift.noDearerThan(wasThrift) {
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
	actsDebug("  CPLAN ok=%v filterNil=%v %v", ok, filter == nil, g.actsPlanNames(cplan))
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
	cnow, _ := j.judge(cplan, all)
	if (!stranded && was.payable < len(j.held)) || ((stranded || over) && (cnow.payable < len(j.held) || costedOvershoots(cplan, all, short, 0))) {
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
		// tap19 (#7423): a frozen source (Mana Vault, #1242) is ranked
		// last, so the costed planner books every land before it, and a
		// try with one land left out still taps the other. When the plan
		// taps a frozen source anyway, it is tried once more with every
		// other ordinary entry left out at once, so the frozen source's
		// spare mana funds the filter: Frost Raptor {2}{U} with Mana
		// Vault, Arcum's Astrolabe, a snow Island and Highland Weald is
		// the Vault and the Astrolabe, not the Vault and the Island with
		// a {C} floating (seed 103306 r3).
		frozen := make(map[uuid.UUID]bool)
		for _, s := range all {
			if s.Frozen {
				frozen[s.CardID] = true
			}
		}
		tapsFrozen := false
		for _, e := range cplan {
			tapsFrozen = tapsFrozen || (frozen[e.CardID] && !isCosted[abilityKey{e.CardID, e.Ref}])
		}
		if tapsFrozen {
			ex := make(map[uuid.UUID]bool, len(excluded)+len(cplan))
			for id, full := range excluded {
				ex[id] = full
			}
			left := 0
			for _, e := range cplan {
				if frozen[e.CardID] || isCosted[abilityKey{e.CardID, e.Ref}] {
					continue
				}
				if full, named := excluded[e.CardID]; named && !full {
					continue
				}
				ex[e.CardID] = true
				left++
			}
			// One left out is the loop above's try.
			if left > 1 {
				if alt, aok := g.autoTapCostedKeepingLocked(p, cost, xValue, ex, wish, filter); aok {
					consider(alt)
				}
			}
		}
	}
	return best, best != nil
}
