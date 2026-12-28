package heuristic

// sacrifice_gain.go — #6724's judged21 window judged-521bde34-1496-s3
// (Config.DrainCountsSacrificeGain).
//
// The bot had Teysa Karlov, Bastion of Remembrance and Spawning Pit out,
// Carrion Feeder in hand and three mana open, against heuristic1 on 2
// with Carmen, Cruel Skymarcher ("whenever a player sacrifices a
// permanent, … you gain 1 life"). Each sacrifice drains heuristic1 for 2
// (Bastion, doubled by Teysa) and gives 1 back, so each nets 1. The
// drain count read Teysa's own death as a 2-point kill and sacrificed
// her, which left heuristic1 on 1 with the doubler gone. The judged line
// casts Carrion Feeder and sacrifices it, then a Spawn, with Teysa
// still on the battlefield.
//
// With the switch on, two things change in the drain count:
//
//   - Each opponent gains back, for each creature the count sacrifices,
//     what its opponent_sacrifice rows gain (Carmen's 1). The drain is
//     a kill only past that.
//   - A creature outlet can die when another outlet stays to sacrifice
//     it (spareOutlets): Carrion Feeder goes to Spawning Pit as fodder.
//     The count still keeps one outlet back, so the last one never dies.

// sacrificeGains is, for each opponent seat, the life it gains for
// each permanent the bot sacrifices: its permanents' opponent_sacrifice
// rows' LifeGain. Nil when none does.
func (st *state) sacrificeGains() map[string]int {
	var out map[string]int
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == st.me || c.Unimplemented {
			continue
		}
		for j := range c.AbilityRows {
			r := &c.AbilityRows[j]
			pp := r.Purpose
			if r.Kind != "triggered" || pp == nil || pp.Fires != "opponent_sacrifice" || pp.LifeGain <= 0 || pp.SacrificedNoncreatureToken {
				continue
			}
			if out == nil {
				out = map[string]int{}
			}
			out[c.Controller] += pp.LifeGain
		}
	}
	return out
}

// drainHit is hit less what each opponent gains back from the deaths
// sacrifices among bodies.
func (st *state) drainHit(hit func(*SeatEval) int, gains map[string]int, bodies []drainBody) func(*SeatEval) int {
	if len(gains) == 0 {
		return hit
	}
	_, _, deaths := drainRun(bodies, nil)
	return func(o *SeatEval) int {
		return hit(o) - deaths*st.sumOnLife(gains, o.ID)
	}
}

// spareOutlets lets a creature outlet die in the count when another
// outlet stays to sacrifice it: every creature outlet when a noncreature
// one is among bodies, and otherwise all but the most valuable. An
// outlet that pings keeps its place, since its ping is the drain.
func spareOutlets(bodies []drainBody) []drainBody {
	keep, stays := -1, false
	for i := range bodies {
		b := &bodies[i]
		if !b.outlet {
			continue
		}
		if !b.creature || b.ping > 0 {
			stays = true
			continue
		}
		if keep < 0 || b.value > bodies[keep].value {
			keep = i
		}
	}
	if keep < 0 {
		return bodies
	}
	out := bodies
	cloned := false
	for i := range bodies {
		b := &bodies[i]
		if !b.outlet || !b.creature || b.ping > 0 || (!stays && i == keep) {
			continue
		}
		if !cloned {
			out = make([]drainBody, len(bodies))
			copy(out, bodies)
			cloned = true
		}
		out[i].outlet = false
	}
	return out
}
