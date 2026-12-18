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
// from the bot when the sweeps resolve at X.
func (st *state) sweepDrainLoss(sweeps []protocol.SweepView, x int, othersOnly bool) int {
	if len(sweeps) == 0 || st.view == nil {
		return 0
	}
	bf := st.view.Battlefield.Cards
	dies := map[string]int{}
	killed := map[int]bool{}
	total := 0
	for i := range bf {
		c := &bf[i]
		if !isCreature(c) {
			continue
		}
		for k := range sweeps {
			s := &sweeps[k]
			switch s.How {
			case "destroy", "damage", "minus", "sacrifice":
			default:
				continue
			}
			if st.sweepRemoves(c, s, st.me, x) >= 1 {
				killed[i] = true
				dies[c.Controller]++
				total++
				break
			}
		}
	}
	if total == 0 {
		return 0
	}
	extra := map[string]int{}
	for i := range bf {
		if bf[i].Controller != st.me {
			extra[bf[i].Controller] += deathExtraTriggers(&bf[i])
		}
	}
	loss := 0
	for i := range bf {
		c := &bf[i]
		if c.Controller == st.me {
			continue
		}
		for _, r := range deathDrainRows(c) {
			n := dies[c.Controller]
			if r.any {
				n = total
			}
			// #6918: an "another creature" row does not see its own
			// source's death.
			if othersOnly && r.othersOnly && killed[i] {
				n--
			}
			per := r.each
			if r.target > 0 && st.closestToDeadFor(c.Controller) {
				per += r.target
			}
			loss += per * n * (1 + extra[c.Controller])
		}
		if killed[i] {
			loss += st.selfDiesDrain(c) * (1 + extra[c.Controller])
		}
	}
	return loss
}

// selfDiesDrain is what c's own "when this dies" rows (Fires self_dies,
// #6712: Kokusho, the Evening Star) drain from the bot when c dies: the
// each-opponent loss and damage, and a target's when the bot is the
// opponent closest to dead.
func (st *state) selfDiesDrain(c *protocol.CardView) int {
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
		n += pp.LoseLifeEachOpponent + pp.DamageEachOpponent
		if e := entryAt(pp, 0); e != nil && st.closestToDeadFor(c.Controller) {
			n += e.LifeLoss + e.Damage
		}
	}
	return n
}

// closestToDeadFor reports whether the bot is the lowest-life opponent
// of seat id, the seat a drain trigger of id's aims at.
func (st *state) closestToDeadFor(id string) bool {
	me := st.myLife()
	for _, e := range st.evals {
		if e == nil || e.Eliminated || e.ID == id || e.ID == st.me {
			continue
		}
		if e.Life < me {
			return false
		}
	}
	return true
}

// sweepDrainCost is what the drains cost the bot at its life, and
// whether the sweep must be refused because they would kill it.
func (p *Policy) sweepDrainCost(st *state, sweeps []protocol.SweepView, x int) (float64, bool) {
	if !p.cfg.PriceSweepDrains {
		return 0, false
	}
	loss := st.sweepDrainLoss(sweeps, x, p.cfg.DrainOthersOnly)
	if loss <= 0 {
		return 0, false
	}
	life := st.myLife()
	if life-loss < p.cfg.LifeFloor {
		return 0, true
	}
	return st.w.LifeCostValue(life, loss), false
}
