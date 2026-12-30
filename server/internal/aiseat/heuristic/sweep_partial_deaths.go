package heuristic

import (
	"math"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sweep_partial_deaths.go is Config.CountPartialSweepDeaths (#9144): what
// a sweep's deaths set off counts the deaths of a partial sweep.
//
// A sweep declared Partial takes partialShare of each creature its class
// holds, because the view does not say which ones its condition spares.
// sweepsKill counted a creature as dead only when a sweep takes it whole,
// so a partial sweep killed nobody for every reader of its deaths: an
// opponent's death drains were never charged, and the refusal of a sweep
// whose drains kill the bot never came up. In #8272's window (bot129, seed
// 12901000, round 10) Kindred Dominance was priced at +65.77 at 14 life
// into Cauldron of Essence and 14 creatures of its controller's.
//
// With the switch on, a creature a sweep may kill counts for partialShare
// of a death, the share the sweep's own price takes of it. Everything the
// deaths set off is counted twice, over the creatures that surely die and
// over those that may die, and the sweep is charged the first plus
// partialShare of the difference. The drains add up creature by creature,
// so for them that is the expected value. A drain's fraction rounds up.
//
// The rules that need a yes or a no:
//
//   - a sweep is refused when the EXPECTED drain would kill the bot. The
//     certain drain is the old zero. The whole possible drain would refuse
//     every conditional sweep beside a Blood Artist at a low life total,
//     when passing there often loses too. The life the expected drain
//     takes is priced on LifeCostValue's curve, steep near zero.
//   - a sweep starts an opponent's drain loop (drain_loop.go) when it is
//     expected to drain at least 1 on that reading.
//   - a kill the bot claims for itself (ownSweepDrainValue's LethalBonus,
//     tutoredWipeKills, sweep_after_kill.go) still needs the certain
//     deaths, and so do heldSweepDeaths, which reorders a turn around
//     them, and sweepTokensKill, which must know that the bot keeps no
//     creature.
//
// The switch also has sweepDrainCost read the permanents the cast spares
// (SparesTarget), which it charged as deaths.

// sweepMayKill is sweepDeaths with every creature one of sweeps may kill
// at X: those that surely die, and those a partial sweep's class holds. It
// is nil when that adds nobody, or with the switch off.
func (st *state) sweepMayKill(sweeps []protocol.SweepView, x int, spares, sure map[string]bool) map[string]bool {
	if !st.partialSweepDeaths {
		return nil
	}
	var out map[string]bool
	for _, c := range st.bfCards() {
		if !isCreature(c) || spares[c.InstanceID] || sure[c.InstanceID] || !st.sweepsMayKill(c, sweeps, x) {
			continue
		}
		if out == nil {
			out = make(map[string]bool, len(sure)+1)
			for id := range sure {
				out[id] = true
			}
		}
		out[c.InstanceID] = true
	}
	return out
}

// sweepsMayKill reports a creature some of c's class may die of: both
// readings of a sweep's class agree that the sweep takes part of it, so
// what sweepShare alone knows is spared (a subtype, an X below its floor)
// is spared here.
func (st *state) sweepsMayKill(c *protocol.CardView, sweeps []protocol.SweepView, x int) bool {
	if st.sweepOutOfRange(c) {
		return false
	}
	for k := range sweeps {
		s := &sweeps[k]
		if sweepIsDeath(s) && st.sweepRemoves(c, s, st.me, x) > 0 && st.sweepShare(c, s, x) > 0 {
			return true
		}
	}
	return false
}

// sweepIsDeath reports a sweep whose victims die: an exile or a bounce is
// no death.
func sweepIsDeath(s *protocol.SweepView) bool {
	switch s.How {
	case "destroy", "damage", "minus", "sacrifice":
		return true
	}
	return false
}

// expectedDeathLoss is loss over the sweeps' deaths at X: what the sure
// deaths cost, plus partialShare of what the possible ones add, rounded up.
func (st *state) expectedDeathLoss(sweeps []protocol.SweepView, x int, spares map[string]bool, loss func(dead map[string]bool) int) int {
	sure := st.sweepDeaths(sweeps, x, spares)
	n := loss(sure)
	if may := st.sweepMayKill(sweeps, x, spares, sure); may != nil {
		n += int(math.Ceil(partialShare * float64(loss(may)-n)))
	}
	return n
}

// expectedDeathValue is expectedDeathLoss for a value by seat.
func (st *state) expectedDeathValue(sweeps []protocol.SweepView, x int, spares map[string]bool, value func(dead map[string]bool) map[string]float64) map[string]float64 {
	sure := st.sweepDeaths(sweeps, x, spares)
	out := value(sure)
	may := st.sweepMayKill(sweeps, x, spares, sure)
	if may == nil {
		return out
	}
	mean := map[string]float64{}
	for id, v := range out {
		mean[id] = (1 - partialShare) * v
	}
	for id, v := range value(may) {
		mean[id] += partialShare * v
	}
	return mean
}
