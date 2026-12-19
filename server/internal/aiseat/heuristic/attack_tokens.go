package heuristic

import (
	"fmt"
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_tokens.go is Config.AttackTokensInKill (#6723): the creature
// tokens a "whenever you attack" row makes attacking each opponent
// count in the all-in kill check.
//
// In a lost game (judged-4e55b92c-1691-s1) the bot had Adeline,
// Resplendent Cathar (10/4) and seven more creatures against a seat on
// 7 with four untapped blockers. Blocking the four biggest leaves 6
// through, so lethalPush said no and the bot sent Adeline at the seat
// on 30 for a two-turn race. But Adeline's trigger makes a 1/1 Human
// tapped and attacking each opponent as the attack is declared, so the
// seat on 7 takes 7. The judge called everything at that seat.
//
// The catalog declares such a row as Fires "you_attack" with
// CreatureTokens and PerOpponent (Adeline's, #6659): one firing makes
// its tokens once for each opponent, at that opponent. With the switch
// on, lethalPush adds those tokens to the swing at the seat it checks,
// each as a 1/1 (the declared row says how many, not how big; 1/1 is
// the smallest creature token and so the bound that errs toward "not
// lethal"). The row fires once whatever attacks, so it counts only
// when the swing has a creature of the bot's in it. Anything else the
// tokens do (Adeline's power counting them) is not added, for the same
// reason.

// attackTokens is the creature tokens the bot's "whenever you attack"
// rows put into an attack at def, as 1/1 stand-ins.
func (st *state) attackTokens(def string) []*protocol.CardView {
	return st.attackTokensOf(st.me, def)
}

// attackTokensOf is the creature tokens seat ctrl's "whenever you attack"
// rows put into an attack at def, as 1/1 stand-ins. An opponent's are
// part of its swing at the bot (commanderMakesSwingLethal, #6660).
func (st *state) attackTokensOf(ctrl, def string) []*protocol.CardView {
	var out []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != ctrl || c.Unimplemented {
			continue
		}
		for ri := range c.AbilityRows {
			r := &c.AbilityRows[ri]
			pp := r.Purpose
			if r.Kind != "triggered" || pp == nil || pp.Fires != "you_attack" || !pp.PerOpponent {
				continue
			}
			for k := 0; k < pp.CreatureTokens; k++ {
				out = append(out, &protocol.CardView{
					InstanceID:      fmt.Sprintf("attack-token:%s:%d:%d", c.InstanceID, ri, k),
					Name:            "Token",
					Controller:      ctrl,
					Owner:           ctrl,
					TypeLine:        "Token Creature",
					Power:           1,
					Toughness:       1,
					IsToken:         true,
					Tapped:          true,
					AttackingTarget: def,
				})
			}
		}
	}
	return out
}

// attackTokensMade is how many creature tokens the bot's "whenever you
// attack" rows make in all, one per live opponent for each per-opponent
// token (Adeline's Humans): the creatures a PowerCountsCreatures
// attacker gains as it attacks.
func (st *state) attackTokensMade() int {
	n := 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || c.Unimplemented {
			continue
		}
		for ri := range c.AbilityRows {
			pp := c.AbilityRows[ri].Purpose
			if c.AbilityRows[ri].Kind != "triggered" || pp == nil || pp.Fires != "you_attack" || !pp.PerOpponent {
				continue
			}
			n += pp.CreatureTokens * len(st.opps)
		}
	}
	return n
}

// grownByAttackTokens is attackers with each one whose power counts the
// creatures its controller controls (PowerCountsCreatures, #6723) grown
// by the `made` tokens the attack makes. Its slice is attackers itself
// when none grows.
func grownByAttackTokens(attackers []*protocol.CardView, made int) []*protocol.CardView {
	if made <= 0 {
		return attackers
	}
	var out []*protocol.CardView
	for i, c := range attackers {
		if c.Purpose == nil || !c.Purpose.PowerCountsCreatures {
			continue
		}
		if out == nil {
			out = slices.Clone(attackers)
		}
		cp := *c
		cp.Power += made
		out[i] = &cp
	}
	if out == nil {
		return attackers
	}
	return out
}
