package heuristic

import (
	"fmt"
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_sweep_drains.go is the bot's own death drains beside its own sweep
// (#6699): the other side of sweep_drains.go.
//
//   - Config.OwnSweepDrains: a sweep is worth what the deaths drain for
//     the bot too. Damnation with Syr Konrad out kills eight other
//     creatures for 8 damage to each opponent, and it priced under a Gray
//     Merchant whose drain is 4 and whose body the Damnation would have
//     killed the turn after (judged-b7662ab8-832-s1).
//   - Config.HeldSweepFeedsDrains: a drain put down before a sweep the bot
//     holds sees that sweep's deaths, not only one a turn. Cruel Celebrant
//     comes back before The Night of the Doctor (judged-b64d60fb-2001-s0).

// ownSweepDrainValue is what the bot's death drains make of the creatures
// the sweeps kill at X, as xDrainCastValue prices a drain: each point at
// DamageToOpponent, LethalBonus for each opponent it kills, and the life
// gained over the bot's own life curve. The deaths and the drains are the
// ones deathDrainsOn counts for the other side. As tutoredWipeKills does,
// it leaves out a creature its controller can save for free and an
// opponent that takes no damage, and it calls no kill on an opponent whose
// own drains gain it life.
func (p *Policy) ownSweepDrainValue(st *state, sweeps []protocol.SweepView, x int, spares map[string]bool) (float64, string) {
	if !p.cfg.OwnSweepDrains || !p.cfg.PriceSweeps || !p.cfg.DeathDrains || st.view == nil {
		return 0, ""
	}
	saved := st.freelySaved(p.cfg, sweeps)
	for id, on := range spares {
		saved[id] = saved[id] || on
	}
	sure := st.sweepDeaths(sweeps, x, saved)
	v, most, kills := p.ownDeathDrainValue(st, sure)
	// #9144 (sweep_partial_deaths.go): a partial sweep's deaths in
	// expectation, and a kill only on the sure ones.
	if may := st.sweepMayKill(sweeps, x, saved, sure); may != nil {
		mv, m, _ := p.ownDeathDrainValue(st, may)
		v += partialShare * (mv - v)
		most += int(partialShare * float64(m-most))
	}
	switch {
	case kills > 0:
		return v + p.cfg.LethalBonus*float64(kills), fmt.Sprintf(" (its deaths drain %d for lethal)", most)
	case v == 0:
		return 0, ""
	}
	return v, fmt.Sprintf(" (its deaths drain %d)", most)
}

// ownDeathDrainValue is what the bot's death drains make of the deaths in
// dead, before any LethalBonus, the most one opponent loses, and how many
// opponents they kill.
func (p *Policy) ownDeathDrainValue(st *state, dead map[string]bool) (v float64, most, kills int) {
	if len(dead) == 0 {
		return 0, 0, 0
	}
	if gain := st.deathGains(dead, p.cfg.DrainOthersOnly); st.myEval != nil && gain > 0 {
		v += st.w.LifeCostValue(st.myEval.Life+gain, gain)
	}
	// The target drains go to one opponent, the closest to dead, as
	// drainTargetValue aims them.
	var low *SeatEval
	opps := st.oneLifeEach(st.opps)
	if st.sweepDeathsInRange {
		// #10329 (emperor_range.go): CR 801.10, a drain reaches no
		// opponent out of the bot's range.
		opps = slices.DeleteFunc(slices.Clone(opps), func(o *SeatEval) bool { return st.outOfMyRange(o.ID) })
	}
	for _, o := range opps {
		if !o.Eliminated && !o.CantLoseLife && !o.NoDamage && (low == nil || o.Life < low.Life) {
			low = o
		}
	}
	if low == nil {
		return 0, 0, 0
	}
	aimed := func(_, loser string) bool { return loser == low.ID }
	for _, o := range opps {
		if o.Eliminated || o.CantLoseLife || o.NoDamage {
			continue
		}
		n := st.deathDrainsAimed(o.ID, st.me, dead, p.cfg.DrainOthersOnly, aimed)
		most = max(most, n)
		v += p.cfg.DamageToOpponent * float64(min(n, max(o.Life, 0)))
		if o.Life > 0 && n >= o.Life && !st.anyOnLife(o.ID, st.gainsOnDeaths) {
			kills++
		}
	}
	return v, most, kills
}

// deathGains is the life the bot's own death drains gain it when the
// creatures in dead die together.
func (st *state) deathGains(dead map[string]bool, othersOnly bool) int {
	own, mult := 0, 1
	for _, c := range st.bfCards() {
		if c.Controller == st.me {
			mult += deathExtraTriggers(c)
			if dead[c.InstanceID] {
				own++
			}
		}
	}
	gain := 0
	for _, c := range st.bfCards() {
		if c.Controller != st.me {
			continue
		}
		for _, r := range deathDrainRows(c) {
			n := own
			if r.any {
				n = len(dead)
			}
			if othersOnly && r.othersOnly && dead[c.InstanceID] {
				n--
			}
			gain += n * mult * r.gain
		}
	}
	return gain
}

// heldSweepDeaths is the most creatures of the bot's, and of every
// player's, that one sweep in the bot's hand kills: one it can pay for
// after its next land and that takes more from the opponents than from
// the bot. Card c, on the battlefield or being put down before it, is not
// counted: self says whether that sweep kills it too.
func (st *state) heldSweepDeaths(cfg Config, c *protocol.CardView) (own, all int, self bool) {
	if !cfg.HeldSweepFeedsDrains || !cfg.PriceSweeps {
		return 0, 0, false
	}
	hand := st.seatHand()
	for i := range hand {
		h := &hand[i]
		if h.InstanceID == c.InstanceID || isLand(h) || manaValue(h.ManaCost, 0) > st.manaSources()+1 {
			continue
		}
		sweeps := heldSweeps(h)
		if len(sweeps) == 0 || st.sweepValueFor(cfg, sweeps, 0, nil) <= 0 {
			continue
		}
		spares := st.freelySaved(cfg, sweeps)
		spares[c.InstanceID] = true
		dead := st.sweepDeaths(sweeps, 0, spares)
		n := 0
		for id := range dead {
			if b := st.bf[id]; b != nil && b.Controller == st.me {
				n++
			}
		}
		if len(dead) > all {
			own, all = n, len(dead)
			self = isCreature(c) && st.sweepsKill(c, sweeps, 0)
		}
	}
	return own, all, self
}

// heldSweeps is the sweeps a card in hand makes when it is cast: the
// card's own, or its first chapter's (The Night of the Doctor).
func heldSweeps(h *protocol.CardView) []protocol.SweepView {
	if ps := cardPurpose(h); len(ps.sweeps) > 0 || !isType(h, "saga") {
		return ps.sweeps
	}
	for i := range h.AbilityRows {
		if r := &h.AbilityRows[i]; r.Kind == "triggered" {
			if r.Purpose != nil && r.Purpose.Sweep != nil {
				return []protocol.SweepView{*r.Purpose.Sweep}
			}
			return nil // the first row is chapter I
		}
	}
	return nil
}

// sweepDeaths is the deaths row r sees when a sweep kills own creatures
// of the bot's and all in all, and the row's own source with them when
// the sweep kills it (self) and it sees its own death. Zero for no sweep.
func (r drainRow) sweepDeaths(own, all int, self bool) int {
	if all == 0 {
		return 0
	}
	n := own
	if r.any {
		n = all
	}
	if self && !r.othersOnly {
		n++
	}
	return n
}
