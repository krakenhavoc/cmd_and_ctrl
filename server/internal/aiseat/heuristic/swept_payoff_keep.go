package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// swept_payoff_keep.go is Config.KeepSweptPayoff (#10323, data186).
//
// Seed 18620403 (Two-Headed Giant, round 7): the bot cast its own
// Damnation with Syr Konrad, the Grim out, priced "its deaths drain 36
// for lethal" against a team at 11. Holding priority over the wipe, it
// fed Carrion Feeder everything dying anyway, and Konrad with them: a
// doomed creature costs (1 - dyingAnyway) of its body, which is nothing,
// and the keep-the-payoff charges (KeepDeathPayoff, lastOutletKeep) only
// hold for a payoff that is not dying anyway. Konrad left before the
// wipe resolved, its deaths drained nothing, and the team lived at 3.
//
// A payoff that dies in the sweep still sees the creatures that die
// beside it (CR 603.10a: leaves-the-battlefield abilities look back in
// time), so a swept payoff is worth every other death of that sweep. With
// the switch on, sacrificing it first is charged Config.DeathPayoff for
// each of its death_payoff rows, for each other creature the same sweep
// kills that the row sees die: the bot's own, or anyone's for
// death_payoff_any_creature. A sweep that exiles or bounces kills
// nothing, so it charges nothing. The creatures being sacrificed with it
// are left out: they die beside it.

// sweptPayoffKeep is the charge for sacrificing c, one of ids, before a
// sweep on the stack that kills it resolves.
func (p *Policy) sweptPayoffKeep(st *state, c *protocol.CardView, ids []string) float64 {
	if !p.cfg.KeepSweptPayoff || p.cfg.DeathPayoff == 0 || c == nil || c.Controller != st.me || !isCreature(c) {
		return 0
	}
	ownRows, anyRows := 0, 0
	for _, r := range c.AbilityRows {
		if r.Kind != "triggered" || r.Purpose == nil || !r.Purpose.DeathPayoff {
			continue
		}
		if r.Purpose.DeathPayoffAnyCreature {
			anyRows++
		} else {
			ownRows++
		}
	}
	if ownRows+anyRows == 0 {
		return 0
	}
	best := 0.0
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		var sweeps []*protocol.SweepView
		if sw := st.triggerSweep(it); sw != nil {
			sweeps = append(sweeps, sw)
		} else if it.Kind == "spell" && !st.doomWaits(i) {
			if card := st.stack[it.SourceCardID]; card != nil {
				for _, pp := range stackItemPurposes(card, it) {
					if pp.Sweep != nil {
						sweeps = append(sweeps, pp.Sweep)
					}
				}
			}
		}
		for _, sw := range sweeps {
			if !sweepKills(sw) {
				continue
			}
			mine := st.sweepRemoves(c, sw, it.Controller, it.XValue)
			if mine <= 0 {
				continue
			}
			var seen float64
			for _, o := range st.bfCards() {
				if o.InstanceID == c.InstanceID || !isCreature(o) || slices.Contains(ids, o.InstanceID) {
					continue
				}
				share := st.sweepRemoves(o, sw, it.Controller, it.XValue)
				if share <= 0 {
					continue
				}
				rows := anyRows
				if o.Controller == st.me {
					rows += ownRows
				}
				seen += share * float64(rows)
			}
			if v := mine * seen; v > best {
				best = v
			}
		}
	}
	return p.cfg.DeathPayoff * best
}

// sweepKills reports whether a sweep's removal is a death: an exile or a
// bounce is not.
func sweepKills(sw *protocol.SweepView) bool {
	switch sw.How {
	case "destroy", "sacrifice", "damage", "minus":
		return true
	}
	return false
}
