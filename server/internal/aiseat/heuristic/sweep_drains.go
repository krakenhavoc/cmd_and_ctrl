package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// sweep_drains.go is Config.PriceSweepDrains (#6712): a sweep is charged
// the life the opponents' death drains take from the bot when the
// creatures it kills die.
//
// A sweep was priced by what it removes from each board and by what it
// leaves for later (wipe_reserve.go), never by what the deaths set off.
// In the lost games of #3615's round 9 the bot cast Wrath of God at 8
// life into an opponent's Syr Konrad, the Grim and seven other creatures
// (t0, seed 5018): Konrad's triggers dealt 7 to each opponent, and the
// bot fell to 1. Another cast Supreme Verdict at 18 life into Cruel
// Celebrant and eight more creatures (t3, seed 5016), and the drains
// killed it. The catalog declares what one death does on the rows that
// drain (death_drain.go, #6610), so the price is in reach.
//
// With the switch on, sweepDrainLoss counts the creatures each declared
// sweep kills (destroy, damage, -N/-N and sacrifice; an exile or a bounce
// is no death), by controller, and for every opposing death_payoff row
// on the battlefield adds what it drains from the bot: each-opponent
// loss and damage on each death the row sees (all of them for a row that
// fires on any creature's death, Syr Konrad's and Blood Artist's, its
// controller's otherwise), times one plus that controller's
// death_extra_triggers (Teysa Karlov). A row's target drain is counted
// when the bot is the opponent closest to dead, as drainTargetValue
// aims it. The leave-the-battlefield triggers look back (CR 603.10a), so
// a payoff the sweep kills still drains, and a killed creature's own
// "when this dies" drain (Fires self_dies: Kokusho) is counted too. The
// cast pays LifeCostValue of that loss, and a loss that is the bot's
// whole life refuses it.

// sweepDrainLoss is the life the opponents' declared death drains take
// from the bot when the sweeps resolve at X, sparing spares. A partial
// sweep's deaths count in expectation (sweep_partial_deaths.go).
func (st *state) sweepDrainLoss(sweeps []protocol.SweepView, x int, spares map[string]bool, othersOnly bool) int {
	if len(sweeps) == 0 || st.view == nil {
		return 0
	}
	if !st.partialSweepDeaths {
		spares = nil // #9144: the cast's spares were charged as deaths
	}
	return st.expectedDeathLoss(sweeps, x, spares, func(dead map[string]bool) int {
		return st.deathDrainsOn(st.me, "", dead, othersOnly)
	})
}

// deathDrainsOn is the life the declared death drains take from seat
// loser when the creatures in dead (by instance ID) die together: those
// of every other seat, or of seat source alone when it is not "".
func (st *state) deathDrainsOn(loser, source string, dead map[string]bool, othersOnly bool) int {
	return st.deathDrainsAimed(loser, source, dead, othersOnly, st.closestToDeadFor)
}

// deathDrainsAimed is deathDrainsOn with the seat a row's target drain hits
// decided by aimed(controller, loser).
func (st *state) deathDrainsAimed(loser, source string, dead map[string]bool, othersOnly bool, aimed func(id, loser string) bool) int {
	if len(dead) == 0 {
		return 0
	}
	counts := func(c *protocol.CardView) bool {
		return !st.sameLife(c.Controller, loser) && (source == "" || c.Controller == source)
	}
	dies, extra := map[string]int{}, map[string]int{}
	tokenDies, tokens := map[string]int{}, 0
	for _, c := range st.bf {
		if dead[c.InstanceID] {
			dies[c.Controller]++
			if c.IsToken {
				tokenDies[c.Controller]++
				tokens++
			}
		}
		if counts(c) {
			extra[c.Controller] += deathExtraTriggers(c)
		}
	}
	times := st.eachLossOn(loser, true) // #9573
	loss := 0
	for _, c := range st.bf {
		if !counts(c) {
			continue
		}
		killed := dead[c.InstanceID]
		for _, r := range deathDrainRows(c) {
			n := dies[c.Controller]
			if r.any {
				n = len(dead)
			}
			// #9480: a token-only row sees the tokens' deaths alone.
			tokenRow := st.drainTokensOnly(r)
			if tokenRow {
				n = tokenDies[c.Controller]
				if r.any {
					n = tokens
				}
			}
			// #6918: an "another creature" row does not see its own
			// source's death.
			if othersOnly && r.othersOnly && killed && (!tokenRow || c.IsToken) {
				n--
			}
			per := r.each * times
			if r.target > 0 && aimed(c.Controller, loser) {
				per += r.target
			}
			loss += per * n * (1 + extra[c.Controller])
		}
		if killed {
			loss += st.selfDiesDrain(c, times, aimed(c.Controller, loser)) * (1 + extra[c.Controller])
		}
	}
	return loss
}

// selfDiesDrain is what c's own "when this dies" rows (Fires self_dies,
// #6712: Kokusho, the Evening Star) drain from an opponent when c dies:
// the each-opponent loss and damage, times over (eachLossOn), and a
// target's when it is aimed at.
func (st *state) selfDiesDrain(c *protocol.CardView, times int, aimed bool) int {
	if c.Unimplemented {
		return 0
	}
	n := 0
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		pp := r.Purpose
		if r.Kind != "triggered" || pp == nil || pp.Fires != "self_dies" {
			continue
		}
		n += times * (pp.LoseLifeEachOpponent + pp.DamageEachOpponent)
		if pp.DamageEachOpponentPower {
			n += times * max(c.Power, 0) // #7141: Flaming Tyrannosaurus
		}
		if e := entryAt(pp, 0); e != nil && aimed {
			n += e.LifeLoss + e.Damage
		}
	}
	return n
}

// closestToDeadFor reports whether seat loser is the lowest-life opponent
// of seat id, the seat a drain trigger of id's aims at. Id's teammate is no
// opponent of it (#9573).
func (st *state) closestToDeadFor(id, loser string) bool {
	l := st.evals[loser]
	if l == nil {
		return false
	}
	for _, e := range st.evals {
		if e == nil || e.Eliminated || e.ID == id || e.ID == loser || (st.readsTeamLife(loser) && st.sameTeam(e.ID, id)) {
			continue
		}
		if e.Life < l.Life {
			return false
		}
	}
	return true
}

// sweepDrainCost is what the drains cost the bot at its life, and
// whether the sweep must be refused because they would kill it.
func (p *Policy) sweepDrainCost(st *state, sweeps []protocol.SweepView, x int, spares map[string]bool) (float64, bool) {
	if st.sweepStartsDrainLoop(p.cfg, sweeps, x, spares) {
		// #8011 (drain_loop.go): the deaths start an opponent's loop.
		return 0, true
	}
	if !p.cfg.PriceSweepDrains {
		return 0, false
	}
	loss := st.sweepDrainLoss(sweeps, x, spares, p.cfg.DrainOthersOnly)
	if loss <= 0 {
		return 0, false
	}
	life := st.myLife()
	if life-loss < p.cfg.LifeFloor {
		return 0, true
	}
	return st.w.LifeCostValue(life, loss), false
}
