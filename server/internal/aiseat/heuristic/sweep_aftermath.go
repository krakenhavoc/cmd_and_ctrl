package heuristic

import (
	"sort"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sweep_aftermath.go is #7090's Config.PriceSweepAftermath: a sweep's
// price counts what its deaths make, not only what it takes.
//
// sweepValueFor took each killed permanent off its controller's board and
// stopped there. On mixed 55205 B T16 the bot used Elspeth, Sun's
// Champion's −3 ("destroy all creatures with power 4 or greater") into
// baseline3's Teysa Karlov, Wurmcoil Engine, Kokusho and Dictate of
// Erebos: Teysa doubled the triggers, Wurmcoil left four 3/3 Wurms,
// Dictate made the bot sacrifice its three Soldiers that had survived
// the sweep, and the Wurms killed it the same round.
//
// With the switch, for every creature a sweep kills (destroy, damage,
// -N/-N or sacrifice: an exile or a bounce is no death), as
// sweepDrainLoss counts them:
//
//   - its own self_dies creature tokens (selfDiesTokens: Wurmcoil's two
//     3/3s) go back on its controller's board, times one plus that
//     player's death_extra_triggers (Teysa);
//   - each death_payoff edict of its controller (isEdict: Dictate of
//     Erebos, Grave Pact) makes every other live seat sacrifice a
//     creature, times the same multiplier. The leave-the-battlefield
//     triggers look back (CR 603.10a), so an edict source the sweep kills
//     still counts. Each seat gives up its cheapest creatures that the
//     sweep leaves, as an edict's victim is its controller's choice.
//
// The drains are sweep_drains.go's (#6712).

// sweepDeaths is, for each creature on the battlefield that one of sweeps
// kills at X, true, skipping spares.
func (st *state) sweepDeaths(sweeps []protocol.SweepView, x int, spares map[string]bool) map[string]bool {
	out := map[string]bool{}
	for _, c := range st.bfCards() {
		if isCreature(c) && !spares[c.InstanceID] && st.sweepsKill(c, sweeps, x) {
			out[c.InstanceID] = true
		}
	}
	return out
}

// sweepsKill reports whether creature c dies to one of the bot's sweeps at
// X: an exile or a bounce is no death.
func (st *state) sweepsKill(c *protocol.CardView, sweeps []protocol.SweepView, x int) bool {
	// #9182 (doomed_twice.go): the copy of a sweep kills what is left.
	if c = st.afterOriginal(c); c == nil || st.sweepOutOfRange(c) {
		return false
	}
	for k := range sweeps {
		s := &sweeps[k]
		if sweepIsDeath(s) && st.sweepRemoves(c, s, st.me, x) >= 1 {
			return true
		}
	}
	return false
}

// sweepAftermath is, by seat, what the deaths of sweeps at X give back
// (negative) or take besides (positive), for sweepValueFor's loss map. A
// partial sweep's deaths count in expectation (sweep_partial_deaths.go).
func (st *state) sweepAftermath(sweeps []protocol.SweepView, x int, spares map[string]bool) map[string]float64 {
	return st.expectedDeathValue(sweeps, x, spares, st.deathAftermath)
}

// deathAftermath is sweepAftermath for the creatures in dead.
func (st *state) deathAftermath(dead map[string]bool) map[string]float64 {
	if len(dead) == 0 {
		return nil
	}
	mult := map[string]int{}
	edicts := map[string]int{}
	deaths := map[string]int{}
	for _, c := range st.bfCards() {
		if c.Unimplemented {
			continue
		}
		mult[c.Controller] += deathExtraTriggers(c)
		if dead[c.InstanceID] {
			deaths[c.Controller]++
		}
		for i := range c.AbilityRows {
			r := &c.AbilityRows[i]
			if pp := r.Purpose; r.Kind == "triggered" && pp != nil && pp.DeathPayoff && isEdict(pp) {
				edicts[c.Controller]++
			}
		}
	}
	out := map[string]float64{}
	for _, c := range st.bfCards() {
		if dead[c.InstanceID] {
			out[c.Controller] -= st.selfDiesTokens(c) * float64(1+mult[c.Controller])
		}
	}
	sacrifices := map[string]int{}
	for seat, e := range edicts {
		n := deaths[seat] * e * (1 + mult[seat])
		if n == 0 {
			continue
		}
		for id, ev := range st.evals {
			if id != seat && ev != nil && !ev.Eliminated {
				sacrifices[id] += n
			}
		}
	}
	for seat, n := range sacrifices {
		var vals []float64
		for _, c := range st.bfCards() {
			if c.Controller == seat && isCreature(c) && !dead[c.InstanceID] {
				vals = append(vals, st.permanentValue(c))
			}
		}
		sort.Float64s(vals)
		for i := 0; i < n && i < len(vals); i++ {
			out[seat] += vals[i]
		}
	}
	return out
}
