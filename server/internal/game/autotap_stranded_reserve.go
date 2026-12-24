package game

import (
	"sort"
	"strings"

	"github.com/google/uuid"
)

// autotap_stranded_reserve.go — #7247: the costed plans with a held
// card's own payment set aside, for unstrandCostedLocked
// (autotap_stranded.go).
//
// Every other alternative that check weighs leaves out one entry of the
// costed plan (alone, or with its twins), and the costed planner then
// refills the gap from its own order. A plan that differs from the first
// in two places at once is never reached: Drogskol Reaver {5}{W}{U}
// tapped the Mountain and the Plains beside Desolate Mire and Rakdos
// Signet, and a held Faeburrow Elder {1}{G}{W} needs both of those lands
// beside Fellwar Stone's {G}. With the Mountain out the planner booked
// the Stone, and with the Plains out it booked the Stone again (seed
// 7522502 r12). Ultimo, Civilization's End spent Command Tower and an
// Island the same way where Overflowing Basin and Sunken Hollow pay
// (seed 7523400 r8).
//
// So the question is asked the other way round, as a player paying by
// hand asks it: set aside what the held card needs, and pay from the
// rest.

// reservedCostedPlansLocked is the costed planner's plans for `cost`
// with the sources one held card's payment would tap left out, for each
// held card `plan` leaves unpayable and each payment heldPaymentsLocked
// finds for it. With `second`, the held card's payments are found from
// what `plan` leaves and one of its own sources at a time instead, since
// the first is only the planner's first find: Selesnya Sanctuary alone
// pays a held {1}{W}, and Experiment Kraj {2}{G}{G}{U}{U} can't spare its
// {G}{W} without a tap more, where Command Tower and the Fetid Heath the
// plan leaves pay that {1}{W} too, and Rakdos Signet stands in for the
// Tower (seed 70501 r9). `filter` is the caller's candidate filter; every
// candidate is allowed when it finds no plan, and the caller weighs what
// that plan spends. At most heldSearchCap solves.
//
// Caller must hold g.mu.
func (g *Game) reservedCostedPlansLocked(p *Player, j *heldJudge, plan tapPlan, cost ParsedCost, xValue int, excluded map[uuid.UUID]bool, wish *autoTapWish, sources []tapSource, filter func(tapSource) bool, second bool) []tapPlan {
	room := mostMana(sources) + p.ManaPool.Total() - cost.GenericWithX(xValue) - len(cost.Required)
	base := make(map[uuid.UUID]bool, len(j.base))
	for id := range j.base {
		base[id] = true
	}
	after := make(map[uuid.UUID]bool, len(base)+len(plan))
	for id := range base {
		after[id] = true
	}
	for _, e := range plan {
		after[e.CardID] = true
	}
	var out []tapPlan
	tries := 0
	done := map[string]bool{}
	for _, h := range j.held {
		j.solves = 0
		if j.payable(h, after) {
			continue
		}
		pays := j.heldPaymentsLocked(p, h, base, room)
		if second {
			first := pays
			pays = nil
			for _, pay := range first {
				done[planCardsKey(pay)] = true
			}
			for _, e := range plan {
				if base[e.CardID] {
					continue // the cast sacrifices it (ADR 0135 §4)
				}
				delete(after, e.CardID)
				pays = append(pays, j.heldPaymentsLocked(p, h, after, room)...)
				after[e.CardID] = true
			}
		}
		for _, pay := range pays {
			key := planCardsKey(pay)
			if done[key] {
				continue
			}
			done[key] = true
			if tries >= heldSearchCap {
				return out
			}
			tries++
			ex := make(map[uuid.UUID]bool, len(excluded)+len(pay))
			for id, full := range excluded {
				ex[id] = full
			}
			for _, e := range pay {
				ex[e.CardID] = true
			}
			alt, ok := g.autoTapCostedKeepingLocked(p, cost, xValue, ex, wish, filter)
			if !ok && filter != nil {
				alt, ok = g.autoTapCostedKeepingLocked(p, cost, xValue, ex, wish, nil)
			}
			if ok {
				out = append(out, alt)
			}
		}
	}
	return out
}

// heldPaymentsLocked is the payments for `h` the judge would find
// (heldJudge.payable) from the sources not in `out`: the ordinary
// planner's and the costed planner's, for the printed cost and for that
// cost less what one land from hand would pay. A cost of more than `room`
// mana, what the board could make beyond the payment itself, is not
// asked: no plan pays both.
//
// Caller must hold g.mu.
func (j *heldJudge) heldPaymentsLocked(p *Player, h heldCard, out map[uuid.UUID]bool, room int) []tapPlan {
	costs := []ParsedCost{h.cost}
	for _, made := range j.lands {
		if c, ok := lessOneSymbol(h.cost, made); ok {
			costs = append(costs, c)
		}
		costs = append(costs, lessEachColoredSymbol(h.cost, made)...)
	}
	var pays []tapPlan
	seen := map[string]bool{}
	for _, c := range costs {
		key := c.String()
		if seen[key] || c.Generic+len(c.Required) > room {
			continue
		}
		seen[key] = true
		if pay, ok := j.g.autoTapWishedLocked(p.ID, c, 0, out, j.solveWish()); ok && len(pay) > 0 {
			pays = append(pays, pay)
		}
		if pay, ok := j.g.autoTapCostedPooledLocked(p, nil, c, 0, out, j.solveWish(), cheapSource); ok && len(pay) > 0 {
			pays = append(pays, pay)
		}
	}
	return pays
}

// mostMana is the most mana `sources` could make with every permanent
// used once, colours aside: its largest output, less what the ability
// owes.
func mostMana(sources []tapSource) int {
	most := map[uuid.UUID]int{}
	for _, s := range sources {
		if n := len(s.Slots) - s.Cost.Generic - len(s.Cost.Required); n > most[s.CardID] {
			most[s.CardID] = n
		}
	}
	total := 0
	for _, n := range most {
		total += n
	}
	return total
}

// planCardsKey names the set of permanents `plan` taps.
func planCardsKey(plan tapPlan) string {
	ids := make([]string, 0, len(plan))
	for _, e := range plan {
		ids = append(ids, e.CardID.String())
	}
	sort.Strings(ids)
	return strings.Join(ids, ",")
}
