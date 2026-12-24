package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_own_pump.go is Config.AttackPricesOwnPumps (#7638): the team
// pump an attack sets off, in the price of the attack.
//
// #6724 (own_attack_pumps.go) counts the bot's own "whenever this
// attacks" team pumps where the bot asks whether a swing kills. The price
// of an attack that doesn't kill still read every creature as it stood:
// judged-584f0a2c-1918-s3 kept Edgar Markov, a 4/4 first striker, home
// from a 5/5 blocker, though its trigger makes it a 5/5 that kills the
// blocker first, and grows the Vampire already attacking in the air.
//
// The trigger resolves before blocks, so with the switch on:
//
//   - attackValue prices the attacker as its own pump, and those of the
//     attackers already declared, leave it.
//   - It adds the power the attacker's own pump gives the attackers
//     already declared, where nothing at their seat can block them. A
//     blockable attacker's extra power counts for nothing.
//   - The wide swing (attack_wide.go) blocks and counts its members as
//     the swing's pumps leave them.
//   - A race or attrition plan (race.go, attrition.go) counts no pump and
//     leaves the pumper home. Once the plan's swing is declared, an
//     attacker whose trigger pumps the team joins it (racePumpExtra).
//
// Only a row on a creature in the swing counts, and only while the attack
// is still to come: afterwards the view's power shows it. The row does
// not say whether the pump lasts, so the creatures that stay home are not
// counted, and a counter that stays is worth no more than a pump.

// ownPumpNote opens what attackValue adds to its reason for the damage a
// pump gives the other attackers.
const ownPumpNote = " (its pump adds "

// ownPumpedSwing is swing as the attack-trigger pumps on its members
// leave it, in the same order, or swing itself with nothing to add. The
// view's cards are not changed.
func (p *Policy) ownPumpedSwing(st *state, swing []*protocol.CardView) []*protocol.CardView {
	if !p.cfg.AttackPricesOwnPumps || st.view == nil || !st.myTurn || !st.attackToCome() {
		return swing
	}
	pumps := false
	for _, a := range swing {
		if a.Controller != st.me {
			return swing
		}
		pumps = pumps || (hasAttackPump(a) && !a.Unimplemented)
	}
	if !pumps {
		return swing
	}
	return attackPumped(swing)
}

// ownPumpedAttack is atk as it attacks beside the attackers already
// declared, and what the damage its own pump adds to theirs is worth.
func (p *Policy) ownPumpedAttack(st *state, atk *protocol.CardView) (*protocol.CardView, float64) {
	if !p.cfg.AttackPricesOwnPumps || st.view == nil {
		return atk, 0
	}
	var others []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == st.me && c.AttackingTarget != "" && c.InstanceID != atk.InstanceID {
			others = append(others, c)
		}
	}
	swing := p.ownPumpedSwing(st, append(others[:len(others):len(others)], atk))
	pumped := swing[len(others)]
	if !hasAttackPump(atk) || len(others) == 0 {
		return pumped, 0
	}
	before := p.ownPumpedSwing(st, others)
	var gain float64
	for i, a := range swing[:len(others)] {
		more := combatPower(a) - combatPower(before[i])
		def := st.evals[a.AttackingTarget]
		if more <= 0 || def == nil || def.NoDamage || p.couldBeBlocked(st, def.ID, a) {
			continue
		}
		gain += float64(more) * p.cfg.DamageToOpponent
	}
	return pumped, gain
}

// couldBeBlocked reports whether seat has an untapped creature that could
// block a.
func (p *Policy) couldBeBlocked(st *state, seat string, a *protocol.CardView) bool {
	for _, b := range defenderBlockers(st, seat) {
		if couldBlock(st, seat, a, b) {
			return true
		}
	}
	return false
}

// ownPumpReason is the suffix attackValue's reason gets for gain.
func ownPumpReason(gain float64) string {
	return fmt.Sprintf("%s%+.2f)", ownPumpNote, gain)
}

// racePumpExtra is the attacker with an attack-trigger team pump that a
// committed race or attrition plan left home, sent at the plan's seat once
// its swing is declared. As pumped, it must be worth sending there
// (attackValue less keepValue, over PassThreshold), and no blocker at the
// seat, nor all of them together, may kill it. The reserve it leaves is
// priced as raceForcingExtra prices it: the bot's life must stay above the
// plan's crack-back plus the biggest power among its opponents' creatures.
func (p *Policy) racePumpExtra(st *state, moves []legal.Move, plan *racePlan) (aiseat.Decision, bool) {
	none := aiseat.Decision{}
	if !p.cfg.AttackPricesOwnPumps || plan == nil || st.myEval == nil {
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
	best, bestVal, why := -1, p.cfg.PassThreshold, ""
	for i := range moves {
		if !plainAttack(moves[i]) || attackTaxValue(moves[i]) > 0 {
			continue
		}
		ap := decode[attackParams](moves[i].Params)
		atk := st.bf[ap.Attacker]
		if atk == nil || atk.Unimplemented || inSwing[ap.Attacker] || ap.Target != plan.target || !hasAttackPump(atk) {
			continue
		}
		up, _ := p.ownPumpedAttack(st, atk)
		if p.blockKills(st, plan.target, up) {
			continue
		}
		v, reason := p.attackValue(st, atk, def, declared, declaredPower)
		if v -= p.keepValue(st, home, atk); v > bestVal {
			best, bestVal, why = i, v, reason
		}
	}
	if best < 0 {
		return none, false
	}
	return aiseat.Decision{
		Index: best,
		Reason: fmt.Sprintf("attack: the race's swing is declared; %s pumps it and no block kills it, %s (%+.2f)",
			st.bf[decode[attackParams](moves[best].Params).Attacker].Name, why, bestVal),
	}, true
}

// blockKills reports whether seat's untapped creatures can kill attacker a
// by blocking it, one alone or all together.
func (p *Policy) blockKills(st *state, seat string, a *protocol.CardView) bool {
	var gang []*protocol.CardView
	for _, b := range defenderBlockers(st, seat) {
		if !couldBlock(st, seat, a, b) {
			continue
		}
		if dies, _ := st.soloExchange(a, b, p.cfg.AttackStrikeOrder); dies {
			return true
		}
		gang = append(gang, b)
	}
	return len(gang) > 1 && gangKills(a, gang)
}
