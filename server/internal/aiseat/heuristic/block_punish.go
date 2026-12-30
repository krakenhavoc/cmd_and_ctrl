package heuristic

import (
	"sort"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_punish.go is Config.BlockDeathPunish (#6701): a block that kills
// the attacker pays for what the attacking player's death triggers do to
// the bot.
//
// attack_blocks.go (#6608, Config.AttackDeathTriggers) prices the bot's
// own death_payoff rows when its attacker dies. The block side had no
// mirror. In a judged window (judged-1869fead-2467-s2) the bot blocked
// Frog Lizard with a 4/4 Fractal that kills it, with the attacking
// player's Grave Pact and Dictate of Erebos on the battlefield (and
// Teysa Karlov doubling them): the Lizard's death made the bot sacrifice
// four of its six creatures. A Kessig Flamebreather chump soaked the same
// 3 damage for one creature.
//
// With the switch on, a block that turns the attacker's death on (the
// group kills it and did not before) costs, for every death_payoff row
// of the attacker's controller other than the attacker's own: an edict
// (a row that removes with no target, isEdict) makes the bot sacrifice
// its cheapest creature, and a drain takes its each-opponent life loss
// at the bot's marginal life; each times one plus that player's
// death_extra_triggers. The bot's creatures are priced by blockerLoss,
// cheapest first, as an edict's victim is its controller's choice.

// attackerDeathCost is what the attacker's death costs the bot through
// its controller's death_payoff rows. drains counts their each-opponent
// drains too: decideBlock leaves them out when Config.BlockDeathTriggers
// counts them with the combat's damage (block_death_triggers.go).
func (p *Policy) attackerDeathCost(st *state, atk *protocol.CardView, drains bool) float64 {
	if !p.cfg.BlockDeathPunish || atk == nil || atk.Controller == st.me {
		return 0
	}
	mult, edicts, drain := 1, 0, 0
	for _, c := range st.bfCards() {
		if c.Controller != atk.Controller || c.Unimplemented {
			continue
		}
		mult += deathExtraTriggers(c)
		if c.InstanceID == atk.InstanceID {
			continue
		}
		for i := range c.AbilityRows {
			r := &c.AbilityRows[i]
			pp := r.Purpose
			if r.Kind != "triggered" || pp == nil || !pp.DeathPayoff {
				continue
			}
			if isEdict(pp) {
				edicts++
				continue
			}
			if drains {
				drain += st.eachLossOn(st.me, true) * (pp.LoseLifeEachOpponent + pp.DamageEachOpponent)
			}
		}
	}
	if edicts == 0 && drain == 0 {
		return 0
	}
	v := 0.0
	if drain > 0 && st.myEval != nil {
		v += float64(drain*mult) * st.w.MarginalLife(st.myEval.Life)
	}
	if n := edicts * mult; n > 0 {
		var vals []float64
		for _, c := range st.bfCards() {
			if c.Controller == st.me && isCreature(c) {
				vals = append(vals, p.blockerLoss(st, c))
			}
		}
		sort.Float64s(vals)
		for i := 0; i < n && i < len(vals); i++ {
			v += vals[i]
		}
	}
	return v
}
