package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// race_trigger_extra.go is Config.RaceSendsTriggerExtras (#8698): a
// committed race or attrition plan counts damage and nothing else, and
// keeps every creature outside its swing home as the reserve. A creature
// whose own attack draws a card or makes a token pays for its attack
// without being needed by the race, as racePumpExtra's pumper does.

// raceTriggerExtra is the attacker a committed race or attrition plan left
// home whose own attack trigger is worth something, sent at the plan's seat
// once its swing is declared, when the attack is worth sending with the
// trigger (over PassThreshold, less keepValue). The
// attack price already charges the block that kills it, so unlike
// racePumpExtra it asks for no safe attack. The reserve it leaves is
// priced as raceForcingExtra prices it: the bot's life must stay above the
// plan's crack-back plus the biggest power among its opponents' creatures.
// An extra already sent is part of the swing the next plan is made from, so
// its absence from home is in that plan's crack-back.
func (p *Policy) raceTriggerExtra(st *state, moves []legal.Move, plan *racePlan) (aiseat.Decision, bool) {
	none := aiseat.Decision{}
	if !p.cfg.RaceSendsTriggerExtras || plan == nil || st.myEval == nil || st.view == nil {
		return none, false
	}
	def := st.evals[plan.target]
	if def == nil || def.NoDamage || def.CantLoseLife {
		return none, false
	}
	biggest := 0
	for i := range st.view.Battlefield.Cards {
		if c := &st.view.Battlefield.Cards[i]; c.Controller != st.me && isCreature(c) {
			biggest = max(biggest, combatPower(c))
		}
	}
	if st.myEval.Life <= plan.crack+biggest {
		return none, false
	}
	inSwing := make(map[string]bool, len(plan.swing))
	for _, c := range plan.swing {
		inSwing[c.InstanceID] = true
	}
	var home []*protocol.CardView
	if p.cfg.AttackKeepsBlockers {
		home = homeBlockers(st)
	}
	declared, declaredPower := declaredAgainst(st, plan.target, p.cfg.FocusNeedsValue)
	best, bestVal, bestTrig, why := -1, p.cfg.PassThreshold, 0.0, ""
	for i := range moves {
		if !plainAttack(moves[i]) || attackTaxValue(moves[i]) > 0 {
			continue
		}
		ap := decode[attackParams](moves[i].Params)
		atk := st.bf[ap.Attacker]
		if atk == nil || atk.Unimplemented || inSwing[ap.Attacker] || ap.Target != plan.target || p.ownAttackTrigger(st, atk) <= 0 {
			continue
		}
		trig := p.attackTriggerValue(st, atk, plan.target)
		v, reason := p.attackValue(st, atk, def, declared, declaredPower)
		v += trig - p.keepValue(st, home, atk) - p.castManaCost(st, []*protocol.CardView{atk})
		if v > bestVal {
			best, bestVal, bestTrig, why = i, v, trig, reason
		}
	}
	if best < 0 {
		return none, false
	}
	return aiseat.Decision{
		Index: best,
		Reason: fmt.Sprintf("attack: the race's swing is declared; %s pays for its attack, %s (attack triggers %+.2f) (%+.2f)",
			st.bf[decode[attackParams](moves[best].Params).Attacker].Name, why, bestTrig, bestVal),
	}, true
}

// ownAttackTrigger is what atk's own "whenever this attacks" rows give the
// bot, one firing each.
func (p *Policy) ownAttackTrigger(st *state, atk *protocol.CardView) float64 {
	var v float64
	for i := range atk.AbilityRows {
		r := &atk.AbilityRows[i]
		if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.Fires == "self_attacks" {
			v += st.firingValue(p.cfg, r.Purpose) + st.declaredTokenBodies(p.cfg, r.Purpose) + p.attackSacrificeValue(st, atk, r.Purpose)
		}
	}
	return v
}
