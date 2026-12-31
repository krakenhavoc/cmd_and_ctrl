package game

import "github.com/google/uuid"

// autotap_held_spawn.go — #10302 (the owner's decision of 2026-12-31,
// ADR 0136's amendment): the held-card climb may sacrifice one Eldrazi
// Spawn or Scion for its {C} where that keeps a held card castable in
// this step that no plan keeps otherwise, unless the token is needed as
// a blocker.
//
// Every other step of keepHeldCardsLocked spends no more sacrifices than
// the first plan did (#7038's bound, tap131's heldThrift.sacs), and a
// sacrifice-self source is planned last (tapSource.LeavesHand's tier). So
// with Forest ×2, Swamp ×2, Temple of Malady and three Spawn, Deep Forest
// Hermit's {3}{G}{G} took both Forests and Squirrel Sovereign's {1}{G}
// stayed in hand, though a player pays with a Spawn and keeps a Forest
// (seed 1270002, turn 20). Ian: "if not [needed as a blocker] then spend
// the scion but a player would most likely not sac the scion unless they
// were trying to cast a big spell so they kept blockers up for saving
// their life totals."
//
// The token is one spendableSpawnsLocked admits (a bare {C}-only Spawn or
// Scion, not the spell's target), with a wider threat than #7562's
// near-lethal read (heldSpawnThreatLocked). Treasures, Gold and every
// other sacrifice stay out of the solve: a Treasure makes any colour, so
// spending it costs the flexibility the held card would want.
//
// ORDERING ONLY, as the other climbs: the same cost from the same
// candidates, a caller's locks and exclusions kept, and the plan carried
// out on a clone first by the caller.

// heldSpawnShare is the share of the controller's life, in fifths, that
// one opponent's creatures must threaten for a Spawn to be kept as a
// blocker: 2/5, the 40% bar #10137 and #10348 set for a big hit.
const heldSpawnShare = 2

// heldSpawnThreatLocked reports whether controller may need its Spawns
// and Scions as blockers before its next turn: #7562's near-lethal read
// (blockerThreatLocked), or one opponent's creatures together having
// power of at least 40% of controller's life. Each opponent attacks in
// its own turn, so that is the hit one chump stands in front of. Tapped
// and summoning-sick creatures count, since they untap first; a creature
// with defender does not.
//
// Caller must hold g.mu.
func (g *Game) heldSpawnThreatLocked(controller uuid.UUID) bool {
	if g.blockerThreatLocked(controller) {
		return true
	}
	p := g.playerByIDLocked(controller)
	if p == nil || g.Battlefield == nil {
		return false
	}
	power := map[uuid.UUID]int{}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller == controller || !c.IsCreature() || HasKeyword(c, "defender") {
			continue
		}
		if o := g.playerByIDLocked(c.Controller); o == nil || o.Eliminated {
			continue
		}
		if pow := c.CurrentPower(); pow > 0 {
			power[c.Controller] += pow
			if power[c.Controller]*5 >= p.Life*heldSpawnShare {
				return true
			}
		}
	}
	return false
}

// spawnForHeldLocked is keepHeldCardsLocked's step for #10302: when
// `best` still leaves a held card unpayable in this step that the board
// could pay for, it climbs once more with one spendable Spawn or Scion
// allowed beyond what the first plan sacrificed, and takes a plan only
// when it leaves strictly more of this step's held cards payable. Every
// other sacrifice source `best` does not already spend is left out of the
// solve, and the plan may spend nothing else the first plan did not
// beyond the one tap oneMoreTapLocked allows.
//
// Caller must hold g.mu.
func (g *Game) spawnForHeldLocked(j *heldJudge, controller uuid.UUID, short ParsedCost, excluded map[uuid.UUID]bool, wish *autoTapWish,
	sources []tapSource, best tapPlan, first heldThrift) tapPlan {
	var now []heldCard
	for _, h := range j.held {
		if h.now {
			now = append(now, h)
		}
	}
	if len(now) == 0 {
		return best
	}
	nj := &heldJudge{g: j.g, controller: j.controller, wish: j.wish, held: now, lands: j.lands, base: j.base, sources: j.sources, paid: j.paid}
	score, spent := nj.judge(best, sources)
	if score.payable == len(now) {
		return best
	}
	if ceiling, _ := nj.judge(nil, sources); ceiling.payable <= score.payable {
		return best
	}
	spawns := g.spendableSpawnsSparingLocked(controller, sources, best, wish, func(id uuid.UUID, plan tapPlan) int {
		return g.spareBlockersUnderLocked(id, plan, g.heldSpawnThreatLocked)
	})
	if len(spawns) == 0 {
		return best
	}
	allowed := make(map[uuid.UUID]bool, len(spawns))
	for _, id := range spawns {
		allowed[id] = true
	}
	ex := make(map[uuid.UUID]bool, len(excluded)+len(sources))
	for id, full := range excluded {
		ex[id] = full
	}
	for _, s := range sources {
		if s.Sacrifices && !allowed[s.CardID] && !best.hasCard(s.CardID) {
			if _, named := ex[s.CardID]; !named {
				ex[s.CardID] = true
			}
		}
	}
	bound := first
	bound.taps++
	bound.sacs++
	bound.dear++
	bound.gone++
	bound.rider = max(first.rider, spent.rider)
	floor := score.payable
	alt, _ := g.climbHeldLocked(nj, controller, short, ex, wish, sources, best, score,
		func(sc heldScore, th heldThrift) bool { return sc.payable > floor && th.noDearerThan(bound) },
		func(a heldScore, at heldThrift, b heldScore, bt heldThrift) bool {
			if a.payable != b.payable {
				return a.payable > b.payable
			}
			if at.sacs != bt.sacs {
				return at.sacs < bt.sacs
			}
			if at.taps != bt.taps {
				return at.taps < bt.taps
			}
			return a.better(b)
		})
	if samePlan(alt, best) {
		return best
	}
	// The one thing spent beyond the first plan is an allowed token: no
	// once-a-turn source or card in its place, and one token at most.
	extra := 0
	for _, e := range alt {
		if best.hasCard(e.CardID) {
			continue
		}
		s, ok := sourceFor(sources, e)
		if !ok {
			return best
		}
		if allowed[e.CardID] {
			extra++
			continue
		}
		if goneSource(s) || s.Sacrifices {
			return best
		}
	}
	if extra > 1 {
		return best
	}
	// And the whole held list does no worse than before.
	before, _ := j.judge(best, sources)
	if after, _ := j.judge(alt, sources); after.payable < before.payable {
		return best
	}
	return alt
}
