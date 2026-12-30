package heuristic

import "slices"

// cast_death_drain.go is Config.CastDeathDrainByLife (#7634): what the
// deaths a cast pays for drain, at the life they are drained from.
//
// sacrificeCost credits each `death_payoff` row Config.DeathPayoff (0.60)
// for each creature, whatever the row does and whoever is close to dead.
// Everywhere else a life lost is priced on the seat's own life curve
// (giftsValue, Weights.lifeChange): next to nothing at 40, and more the
// deeper the seat is in the danger zone. So with the last opponent at 5
// Cauldron of Essence's "each opponent loses 1 life and you gain 1 life"
// counted 0.60, where a spell aimed at that seat for the same life counts
// 3.48. On judged-9c0352b2-1793-s1 that kept Deadly Dispute, sacrificing
// a 3/3 Elephant token, below passing.
//
// With the switch on, what the declared drain rows (deathDrainRows) take
// and gain over the cast's deaths is priced by giftsValue, all of it at
// once because the curve is not a line, and it replaces those rows' flat
// credit when it is more. It is never less: the flat credit stays the
// floor, so nothing changes while nobody is in the danger zone.
//
// Only a cast is read this way. An activated outlet can sacrifice the
// same creature later, when the drains kill (drain_win.go,
// lethal_search.go), and until then the creature still blocks; priced by
// life it would feed the board away one life at a time. A spell's cost
// is paid once, with the spell.
//
// Not counted: the bot's commander (ADR 0126 §7: sacrificing one for the
// payoffs is not worth it), a creature whose death triggers nothing
// (deathStopped), a seat that can't lose life or takes no damage or, for
// a target drain, can't be targeted, a gain the bot can't have, and the
// extra triggers of a Teysa Karlov, which the flat credit leaves out too.

// castDrainCredit is what the deaths of the creatures among ids, the
// permanents a cast sacrifices, drain beyond the flat DeathPayoff
// sacrificeCost has credited. Never below zero.
func (p *Policy) castDrainCredit(st *state, ids []string) float64 {
	if !p.cfg.CastDeathDrainByLife || len(ids) == 0 || st.seat == nil {
		return 0
	}
	deaths := 0
	for _, id := range ids {
		if c := st.bf[id]; c != nil && c.Controller == st.me && isCreature(c) && !c.IsCommander && !st.deathStopped(c) {
			deaths++
		}
	}
	if deaths == 0 {
		return 0
	}
	rows, each, target, gain := 0, 0, 0, 0
	for _, c := range st.bfCards() {
		// A payoff sacrificed itself is left out, as deathPayoffRows
		// leaves it out.
		if c.Controller != st.me || slices.Contains(ids, c.InstanceID) {
			continue
		}
		for _, r := range deathDrainRows(c) {
			rows++
			each += r.each
			target += r.target
			gain += r.gain
		}
	}
	if rows == 0 {
		return 0
	}
	gifts := map[string]*giftAmounts{}
	var aim *SeatEval
	for _, o := range st.opps {
		if o.Eliminated || o.CantLoseLife || o.NoDamage {
			continue
		}
		if each > 0 {
			gifts[o.ID] = &giftAmounts{lifeLoss: each * deaths}
		}
		// The target drains go at the seat closest to dead, as
		// drainTargetValue aims them.
		if !st.seatShielded(o.ID) && (aim == nil || o.Life < aim.Life) {
			aim = o
		}
	}
	if target > 0 && aim != nil {
		if gifts[aim.ID] == nil {
			gifts[aim.ID] = &giftAmounts{}
		}
		gifts[aim.ID].lifeLoss += target * deaths
	}
	if gain > 0 && !st.seat.CantGainLife && !st.seat.LifeTotalLocked {
		gifts[st.me] = &giftAmounts{lifeGain: gain * deaths}
	}
	return max(p.giftsValue(st, gifts, nil)-p.cfg.DeathPayoff*float64(rows*deaths), 0)
}
