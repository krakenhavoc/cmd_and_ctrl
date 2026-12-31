package game

import (
	"slices"

	"github.com/google/uuid"
)

// autotap_spawn.go — #7562 (the owners' decision of 2026-12-23, ADR
// 0136's amendment): where a payment would crack a Treasure or a Gold
// for mana of no particular colour and an Eldrazi Spawn or Scion could
// pay it instead, the Spawn is sacrificed and the Treasure's any-colour
// mana is kept. Unless the body is needed more as a blocker
// (autotap_blocker.go).
//
// #1242 ranks a sacrificed creature body behind every other sacrifice
// (tapSource.SacrificesCreature), so a Spawn kept to chump-block was not
// spent. That order stands everywhere else, and it stays the order both
// comparators and every retry after them work in. This is one step on
// the finished plan, and not a key in the generic comparator, for two
// reasons:
//
//   - The three rules have no common order. #1242 keeps a Spawn behind
//     every noncreature sacrifice, a Treasure against such a source keeps
//     its own order, and a Treasure can sort ahead of one of them (a
//     utility land's Keep, a point of life). A key that put the Spawn
//     ahead of the Treasure would have to move one of the other two.
//   - The retries after the recruit rank plans, not sources. The held
//     cards' judge counts a Spawn as a mana creature (#6690's Keep) and
//     would put the Treasure back.
//
// Every plan that leaves the planner passes through it: the ordinary and
// the costed plan of autoTapTopUpMemoLocked, and the pool-blind planner
// behind AutoTapForCost (autoTapPreferringLocked).

// spawnForTreasureLocked is `plan`, which pays `cost` for `controller`,
// with each Treasure or Gold it cracks (keepableTreasure) replaced by an
// Eldrazi Spawn or Scion it leaves alone (spendableSpawnsLocked), where
// the plan's other sources and the Spawn still pay. The planner itself
// answers that, from those candidates alone, so a Treasure that is there
// for a colour stays.
//
// ORDERING ONLY: one source for one source of the same amount, the cost
// and the candidates are the same, and a caller's locks and exclusions
// stay excluded. A payment that needs no sacrifice has no Treasure in its
// plan and is not touched.
//
// Caller must hold g.mu.
func (g *Game) spawnForTreasureLocked(controller uuid.UUID, plan tapPlan, cost ParsedCost, xValue int, excluded map[uuid.UUID]bool, wish *autoTapWish) tapPlan {
	if !slices.ContainsFunc(plan, func(e plannedTap) bool { return g.treasureOrGoldLocked(e.CardID) }) {
		return plan
	}
	sources := gatherWishedSources(g, controller, excluded, wish)
	spawns := g.spendableSpawnsLocked(controller, sources, plan, wish)
	if len(spawns) == 0 {
		return plan
	}
	cost = cost.unfolded()
	// A symbol widened to any mana (#1589) is not a generic pip: a
	// Treasure booked for its printed colour keeps paying it.
	widened := slices.ContainsFunc(cost.Required, func(r ColorRequirement) bool { return r.AnyMana })
	sortTapSources(sources)
	for _, e := range plan {
		if len(spawns) == 0 {
			break
		}
		if !g.treasureOrGoldLocked(e.CardID) || e.Prefer != "" {
			continue
		}
		if widened && slices.ContainsFunc(e.Slots, func(s plannedSlot) bool { return s.Color != "" }) {
			continue
		}
		if s, ok := sourceFor(sources, e); !ok || !keepableTreasure(s) {
			continue
		}
		alt, ok := g.solveSwappedLocked(controller, plan, e.CardID, spawns[0], sources, cost, xValue, excluded, wish)
		if !ok || !g.keepsColorlessCardsLocked(controller, plan, alt, sources, excluded, wish) {
			continue
		}
		plan, spawns = alt, spawns[1:]
	}
	return plan
}

// solveSwappedLocked solves `cost` from the abilities `plan` books, with
// permanent `out` left out and `in` added.
//
// Caller must hold g.mu.
func (g *Game) solveSwappedLocked(controller uuid.UUID, plan tapPlan, out, in uuid.UUID, sources []tapSource, cost ParsedCost, xValue int, excluded map[uuid.UUID]bool, wish *autoTapWish) (tapPlan, bool) {
	costed := false
	refs := map[uuid.UUID]string{}
	for _, e := range plan {
		costed = costed || e.Costed
		refs[e.CardID] = e.Ref
	}
	only := func(s tapSource) bool {
		ref, booked := refs[s.CardID]
		return s.CardID == in || (booked && ref == s.Ref && s.CardID != out)
	}
	var alt tapPlan
	var ok bool
	if costed {
		alt, ok = g.autoTapCostedKeepingLocked(g.playerByIDLocked(controller), cost, xValue, excluded, wish, only)
	} else {
		alt, ok = g.solveTapPlanPassLocked(controller, keepSources(sources, only), cost, xValue, wish, false)
	}
	return alt, ok && plannedPermanents(alt) <= plannedPermanents(plan)
}

// treasureOrGoldLocked reports a noncreature permanent that is a Treasure
// or a Gold. An animated one is a creature body like any other (#1242).
//
// Caller must hold g.mu.
func (g *Game) treasureOrGoldLocked(id uuid.UUID) bool {
	c, ok := g.battlefieldCardLocked(id)
	return ok && c != nil && !c.IsCreature() && (c.HasSubtype("Treasure") || c.HasSubtype("Gold"))
}

// keepableTreasure reports a candidate worth keeping for its colours: it
// is sacrificed for exactly one mana of any colour, and the spell reads
// nothing of it (the wish #1212, the colours spent and riders #3853).
func keepableTreasure(s tapSource) bool {
	return s.Sacrifices && len(s.Slots) == 1 && len(sourceColorIdx(s)) == 5 &&
		!s.Wanted && !s.ReadsColor && s.RiderRank == 0
}

// spendableSpawnsLocked is the Eldrazi Spawn and Scion tokens among
// `sources` that `plan` does not spend and that may be sacrificed in a
// Treasure's place, in the board's order. Such a token
//
//   - has one mana ability to plan, sacrificing it for a single {C}: one
//     that also makes a colour or taps for its mana (Cryptolith Rite) is
//     worth more than that;
//   - carries no counter and nothing attached, so it is the bare 0/1 or
//     1/1 body the decision weighed;
//   - is not a target of the spell or ability being paid for, which would
//     lose it; and
//   - is not needed as a blocker (spareBlockersLocked, autotap_blocker.go).
//
// Any other creature keeps #1242's place behind the Treasure: a card that
// sacrifices itself for mana (Generator Servant, Blood Pet) costs a card,
// and a token that makes coloured mana gives up a colour as well as the
// body.
//
// Caller must hold g.mu.
func (g *Game) spendableSpawnsLocked(controller uuid.UUID, sources []tapSource, plan tapPlan, wish *autoTapWish) []uuid.UUID {
	return g.spendableSpawnsSparingLocked(controller, sources, plan, wish, g.spareBlockersLocked)
}

// spendableSpawnsSparingLocked is spendableSpawnsLocked with the blocker
// read passed in: `spare` is how many untapped bodies the controller can
// give up beside `plan`. The held-card climb (autotap_held_spawn.go,
// #10302) reads it with a wider threat.
//
// Caller must hold g.mu.
func (g *Game) spendableSpawnsSparingLocked(controller uuid.UUID, sources []tapSource, plan tapPlan, wish *autoTapWish,
	spareFor func(uuid.UUID, tapPlan) int) []uuid.UUID {
	rows := map[uuid.UUID]int{}
	for i := range sources {
		rows[sources[i].CardID]++
	}
	spare := -1 // untapped creatures to spare, read once a Spawn turns up
	var out []uuid.UUID
	for i := range sources {
		s := &sources[i]
		if !s.SacrificesCreature || rows[s.CardID] != 1 || plan.hasCard(s.CardID) || slices.Contains(wish.targets(), s.CardID) {
			continue
		}
		if len(s.Slots) != 1 || !colourlessOnly(s.Slots[0]) || s.costTier() != 0 || s.RiderRank != 0 || s.Restricted {
			continue
		}
		c, ok := g.battlefieldCardLocked(s.CardID)
		if !ok || c == nil || !IsTokenPtr(c) || !(c.HasSubtype("Spawn") || c.HasSubtype("Scion")) {
			continue
		}
		if g.carriesAnythingLocked(c) {
			continue
		}
		if !c.Tapped {
			// A tapped body can't block, so it is never one to keep.
			if spare < 0 {
				spare = spareFor(controller, plan)
			}
			if spare == 0 {
				continue
			}
			spare--
		}
		out = append(out, s.CardID)
	}
	return out
}

// carriesAnythingLocked reports whether `c` has a counter on it or an
// Aura or Equipment attached to it.
//
// Caller must hold g.mu.
func (g *Game) carriesAnythingLocked(c *Card) bool {
	for _, n := range c.Counters {
		if n > 0 {
			return true
		}
	}
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].IsAttachedTo(c.InstanceID) {
			return true
		}
	}
	return false
}

// keepsColorlessCardsLocked reports whether `alt` leaves at least as many
// of the held cards that print a {C} payable as `plan` does. That is the
// one thing a Spawn pays and a Treasure does not (#6938): with Eldritch
// Immunity in hand the Spawn is the source to keep.
//
// Caller must hold g.mu.
func (g *Game) keepsColorlessCardsLocked(controller uuid.UUID, plan, alt tapPlan, sources []tapSource, excluded map[uuid.UUID]bool, wish *autoTapWish) bool {
	held := slices.DeleteFunc(heldCardsForWish(g, controller, wish), func(h heldCard) bool {
		return !slices.ContainsFunc(h.cost.Required, func(r ColorRequirement) bool { return slices.Contains(r.Options, "C") })
	})
	if len(held) == 0 {
		return true
	}
	j := &heldJudge{g: g, wish: wish, controller: controller, held: held, lands: wish.landDropColors(g, controller), base: excluded,
		sources: heldSourceMemo(g, wish)}
	was, _ := j.judge(plan, sources)
	now, _ := j.judge(alt, sources)
	return now.payable >= was.payable
}
