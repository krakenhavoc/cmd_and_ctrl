package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// outlet_last_death.go — #6724's judged34 window judged-298702df-1662-s0
// (Config.DrainCountsOutletDeath).
//
// The last opponent was on 2 life. The bot had Carrion Feeder
// ("Sacrifice a creature: Put a +1/+1 counter on this creature"),
// Vindictive Vampire ("Whenever another creature you control dies, this
// creature deals 1 damage to each opponent and you gain 1 life") and
// Typhoid Rats. The Rats sacrificed to the Feeder, then the Feeder
// sacrificed to itself, is two triggers and the game. The bot passed:
// the drain count (death_drain.go) always keeps one outlet back, so it
// saw one death that drains, the Rats'.
//
// An outlet whose cost is "sacrifice a creature" can pay with itself as
// the last sacrifice. With the switch on, when the ordinary count finds
// no kill, outletDeathDrain counts the deaths to one such outlet and
// then its own. The other creatures die in the usual order, only as many
// as the kill needs, so the "another creature" payoffs are still there
// to see the outlet die. The outlet goes only as the death that
// completes the kill. "Sacrifice another creature" (Warren Soultrader)
// never offers the outlet itself, so it is not read this way: the move
// has to be on offer.

// outletDeathDrain is the next sacrifice of a drain kill that ends with
// a creature outlet sacrificed to itself, and whether there is one.
func (p *Policy) outletDeathDrain(st *state, moves []legal.Move, b lethalBoard) (aiseat.Decision, bool) {
	if !p.cfg.DrainCountsOutletDeath || !b.drains || !b.outlet || st.myEval == nil {
		return aiseat.Decision{}, false
	}
	opps := make([]*SeatEval, 0, len(b.opps))
	alone := 0
	for _, o := range b.opps {
		if b.precomb && b.baseHits[o.ID] >= o.Life {
			alone++
		}
		// The whole board is spent on this, so a seat that a damage
		// drain may not reach is left out.
		if !o.NoDamage {
			opps = append(opps, o)
		}
	}
	for i := range moves {
		src, victim, ok := st.freeOutletSacrifice(moves[i])
		if !ok || src != victim || len(decode[activateParams](moves[i].Params).Targets) > 0 {
			continue
		}
		index := decode[activateParams](moves[i].Params).AbilityIndex
		row := rowAt(src, index)
		if !hasSacrificeOutlet(src) || row == nil {
			continue
		}
		// What else this outlet can sacrifice, by creature.
		fodder := map[string]int{}
		for j := range moves {
			s, v, ok := st.freeOutletSacrifice(moves[j])
			if ok && s == src && v != src && decode[activateParams](moves[j].Params).AbilityIndex == index {
				fodder[v.InstanceID] = j
			}
		}
		bodies := make([]drainBody, len(b.drainBodies))
		copy(bodies, b.drainBodies)
		self := -1
		for j := range bodies {
			_, dies := fodder[bodies[j].id]
			bodies[j].creature = bodies[j].creature && dies
			bodies[j].outlet = false
			// Every sacrifice here goes to src, not to a pinger.
			bodies[j].ping = 0
			if bodies[j].id == src.InstanceID {
				self = j
			}
		}
		// An outlet that is exiled instead of dying (Rest in Peace) drains
		// nothing.
		if self < 0 || bodies[self].stopped {
			continue
		}
		order := deathOrder(bodies)
		best, bestN := lethalPlan{kills: alone}, -1
		for n := 0; n <= len(order); n++ {
			if row.LifeCost*(n+1) >= st.myEval.Life {
				break
			}
			deaths := append(append(make([]int, 0, n+1), order[:n]...), self)
			each, target := drainInOrder(bodies, deaths)
			if each+target <= 0 {
				continue
			}
			hit := func(o *SeatEval) int { return -len(deaths) * b.sacGains[o.ID] }
			if plan := drainKills(opps, hit, each, target); plan.kills > best.kills {
				best, bestN = plan, n
			}
		}
		if bestN < 0 {
			continue
		}
		next := i
		if bestN > 0 {
			next = fodder[bodies[order[0]].id]
		}
		name := best.target
		for _, s := range st.view.Seats {
			if s.ID == best.target {
				name = s.Name
			}
		}
		return aiseat.Decision{
			Index: next,
			Reason: fmt.Sprintf("drain kill: %d sacrifices, %s last to itself, kill %d, %s first",
				bestN+1, src.Name, best.kills, name),
		}, true
	}
	return aiseat.Decision{}, false
}
