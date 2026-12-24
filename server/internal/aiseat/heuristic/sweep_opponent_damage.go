package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// sweep_opponent_damage.go is #7655's Config.PriceSweepOpponentDamage: a
// damage sweep that also hits each opponent is worth that damage.
//
// Chandra's Ignition ("target creature you control deals damage equal to
// its power to each other creature and each opponent") declared its sweep,
// and the damage to the opponents was worth nothing. In
// judged-207ddd13-1306-s2 that is 8 to each of three opponents, one of them
// on 14 with the 8/8 flier still to attack.
//
// The sweep now says so (SweepView.DamagesOpponents), at the sweep's own
// amount: the announced X, or a count already taken (sweep_count.go). A
// printed amount is PurposeView.DamageEachOpponent, which this does not
// price. Each live opponent's damage is priced by giftsValue,
// which prices every declared damage: DamageToOpponent a point at the
// opposition weights, the premium for a seat in danger, and LethalBonus for
// a seat it kills. No weight is new.
//
// The kill search (lethal_search.go) counts it as damage to each opponent.
// A sweep that kills the bot's own creatures left its line no attack; one
// that spares the creature dealing the damage leaves that creature's. The
// blockers it kills are still counted as blocking, and a damage amplifier is
// not counted for damage a creature deals, since its colours are not the
// spell's: both err on the safe side.

// sweepOpponentDamage is the damage sweeps deal each opponent at X.
func sweepOpponentDamage(sweeps []protocol.SweepView, x int) int {
	n := 0
	for i := range sweeps {
		s := &sweeps[i]
		if !s.DamagesOpponents || s.How != "damage" || s.AmountCounted != "" {
			continue
		}
		if s.AmountIsX {
			n += max(x, 0)
		} else {
			n += max(s.Amount, 0)
		}
	}
	return n
}

// sweepOpponentDamageValue is what that damage is worth.
func (p *Policy) sweepOpponentDamageValue(st *state, sweeps []protocol.SweepView, x int) float64 {
	n := 0
	if p.cfg.PriceSweepOpponentDamage {
		n = sweepOpponentDamage(sweeps, x)
	}
	if n <= 0 {
		return 0
	}
	hits := map[string]*giftAmounts{}
	for _, o := range st.opps {
		if o != nil && !o.Eliminated && !o.CantLoseLife {
			hits[o.ID] = &giftAmounts{damage: n}
		}
	}
	return p.giftsValue(st, hits, nil)
}

// sweepHitsOpponents adds to kill piece k what the sweep of pv deals each
// opponent, and the creature of the bot's it spares.
func (p *Policy) sweepHitsOpponents(st *state, k *killPiece, pv *protocol.PurposeView, cp castParams) {
	if !p.cfg.PriceSweepOpponentDamage || pv.Sweep == nil || !pv.Sweep.DamagesOpponents {
		return
	}
	sweeps := []protocol.SweepView{*pv.Sweep}
	if p.cfg.CountSweeps {
		sweeps, _ = st.countedSweeps(sweeps, cp.Targets)
	}
	n := sweepOpponentDamage(sweeps, cp.XValue)
	if n <= 0 {
		return
	}
	k.eachOpp += n
	if !pv.Sweep.SparesTarget {
		k.dmgEach = append(k.dmgEach, n)
		return
	}
	for _, t := range cp.Targets {
		if c := st.bf[t.ID]; c != nil && c.Controller == st.me && isCreature(c) {
			k.spares = t.ID
		}
	}
}

// anySparingKill reports whether a sweep that spares its target is a kill
// beside every other piece: searchKill's bound, which casts every sweep at
// once and so leaves no creature spared by all of them.
func (p *Policy) anySparingKill(st *state, b lethalBoard, noWipe, all []*killPiece) bool {
	for _, k := range all {
		if k.wipesOwn && k.spares != "" && p.anyKill(st, b, append(noWipe[:len(noWipe):len(noWipe)], k), true) {
			return true
		}
	}
	return false
}

// sparedByAll is the creature every sweep of the bot's own creatures in the
// line spares, "" when there is none.
func sparedByAll(line []*killPiece) string {
	id := ""
	for _, k := range line {
		if !k.wipesOwn {
			continue
		}
		if k.spares == "" || (id != "" && k.spares != id) {
			return ""
		}
		id = k.spares
	}
	return id
}

// othersTapped is tapped with every creature of the bot's but id, on the
// battlefield or among the line's bodies: none of them attacks.
func (st *state) othersTapped(id string, bodies []*protocol.CardView, tapped map[string]bool) map[string]bool {
	out := map[string]bool{}
	for t := range tapped {
		out[t] = true
	}
	for i := range st.view.Battlefield.Cards {
		if c := &st.view.Battlefield.Cards[i]; c.Controller == st.me && c.InstanceID != id {
			out[c.InstanceID] = true
		}
	}
	for _, c := range bodies {
		out[c.InstanceID] = true
	}
	return out
}
